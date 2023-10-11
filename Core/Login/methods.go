package login

import (
	capsolver "Telegram/Core/Capsolver"
	client "Telegram/Core/Client"
	generator "Telegram/Core/Generator"
	logger "Telegram/Core/Log"
	types "Telegram/Core/Types"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

func (in *Instance) SolveCaptcha(siteKey string) (*capsolver.CaptchaResponse, error) {
	task := map[string]interface{}{
		"type":       "ReCaptchaV3EnterpriseTask",
		"websiteURL": "https://accounts.spotify.com/en/login",
		"websiteKey": siteKey,
		"pageAction": "accounts/login",
		"minScore":   0.9,
		"proxy":      in.CaptchaProxy,
	}

	if in.CaptchaProxy == "" {
		task["type"] = "ReCaptchaV3EnterpriseTaskProxyless"
		delete(task, "proxy")
	}

	solver := capsolver.NewSolver(in.CaptchaKey, in.CaptchaRetries)

	err := solver.CreateTask(task)

	if err != nil {
		return nil, err
	}

	result, err := solver.GetTaskResult()

	if err != nil {
		return nil, err
	}

	return result, nil
}

func (in *Instance) GetSession() error {
	request := client.Request("GET", "https://accounts.spotify.com/en/login", nil, client.NoHeaders, true, in.Client)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok {
		return fmt.Errorf("could not get session, Status Code: %v", request.StatusCode)
	}

	in.FlowId = generator.ParseJsonString(request.Body, "flowCtx")
	in.Csrf = GetCookie(request.Request.Cookies(), "sp_sso_csrf_token")

	return nil
}

func (in *Instance) HandleLoginError(c *client.RequestResponse) error {
	if c.Json["result"] == "ok" {
		return nil
	}

	switch c.Json["error"].(string) {
	case "errorUnknown":
		logger.LogError(logger.GetStackTrace(), "Could not login due to errorUnknown, trying again.")
		return in.LoginPassword()
	case "errorInvalidCredentials":
		return ErrorInvalidCredentials
	default:
		return errors.New(c.Json["error"].(string))
	}
}

func (in *Instance) LoginPassword() error {
	captchaKey, err := func() (string, error) {
		response, err := in.SolveCaptcha("6LfCVLAUAAAAALFwwRnnCJ12DalriUGbj8FW_J39")

		if err != nil {
			return "", err
		}

		return response.CaptchaKey, nil
	}()

	if err != nil {
		return err
	}

	payload := func() string {
		query := url.Values{}

		query.Set("username", in.Email)
		query.Set("password", in.Password)
		query.Set("remember", "true")
		query.Set("recaptchaToken", captchaKey)
		query.Set("continue", "https://accounts.spotify.com/en/status")
		query.Set("flowCtx", in.FlowId)

		return query.Encode()
	}()

	request := client.Request("POST", "https://accounts.spotify.com/login/password", strings.NewReader(payload), map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
		"X-CSRF-Token": in.Csrf,
	}, true, in.Client)

	if request.Error != nil {
		return request.Error
	}

	in.Csrf = GetCookie(request.Request.Cookies(), "sp_sso_csrf_token")

	return in.HandleLoginError(&request)
}

func (in *Instance) GetOverview() error {
	url := `https://www.spotify.com/account/overview/?flow_ctx=` + in.FlowId

	request := client.Request("GET", url, nil, client.NoHeaders, true, in.Client)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok {
		return fmt.Errorf("could not overview, Status Code: %v", request.StatusCode)
	}

	in.UserID = GetUserID(request.Body)

	return nil
}

func (in *Instance) IsPlanFree() (bool, error) {
	url := "https://www.spotify.com/tr-en/api/account/v2/plan/"

	request := client.Request("GET", url, nil, map[string]string{}, true, in.Client)

	if request.Error != nil {
		return false, request.Error
	}

	if !request.Ok {
		if request.StatusCode == 401 {
			return false, ErrorInvalidCookies
		}

		return false, fmt.Errorf("could not get plan info, Status Code: %v", request.StatusCode)
	}

	var Response GetPlanInfo

	if err := json.NewDecoder(bytes.NewBuffer(request.Body)).Decode(&Response); err != nil {
		return false, err
	}

	return Response.Plan.Name == "Spotify Free", nil
}

func (in *Instance) Login() error {
	var SESSION_SAVED bool = false

	// Check if there is a saved session
	err := in.Client.LoadAllCookies(&client.SavedCookies{
		JsonPath: "Output/instances.json",
		Mutex:    in.Mutex,
		JsonPayload: &types.JsonTags{
			Email:           in.Email,
			SpotifyPassword: in.Password,
			EmailPassword:   GetEmailPassword(in.Email),
		},
	})

	SESSION_SAVED = !errors.Is(err, client.ErrorNoSessionSaved)

	if err != nil && SESSION_SAVED {
		return err
	}

retry:
	if !SESSION_SAVED {
		if err := in.GetSession(); err != nil {
			return err
		}

		if err := in.LoginPassword(); err != nil {
			return err
		}

		if err := in.GetOverview(); err != nil {
			return err
		}
	}

	if !SESSION_SAVED {
		if err := in.SaveSession(); err != nil {
			return fmt.Errorf("could not save session, Error: %v", err)
		}
	}

	checkPlan, err := in.IsPlanFree()

	if err != nil {
		if errors.Is(err, ErrorInvalidCookies) && SESSION_SAVED {
			SESSION_SAVED = false
			goto retry
		}

		return err
	}

	in.HasPremium = !checkPlan

	return nil
}
