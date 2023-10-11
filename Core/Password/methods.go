package password

import (
	capsolver "Telegram/Core/Capsolver"
	client "Telegram/Core/Client"
	generator "Telegram/Core/Generator"
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

func (in *Instance) SolveCaptcha(siteKey, proxy string) (*capsolver.CaptchaResponse, error) {
	task := map[string]interface{}{
		"type":       "ReCaptchaV3EnterpriseTask",
		"websiteURL": "https://accounts.spotify.com/en/password-reset",
		"websiteKey": siteKey,
		"pageAction": "password_reset_web/recovery",
		"minScore":   0.9,
		"proxy":      proxy,
	}

	if proxy == "" {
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
	request := client.Request("GET", "https://www.spotify.com/password-reset", nil, client.NoHeaders, true, *in.Client)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok {
		return fmt.Errorf("could not get password reset site, Status Code: %v", request.StatusCode)
	}

	in.CsrfToken = generator.ParseJsonString(request.Body, "csrf")

	return nil
}

func (in *Instance) SendPasswordReset() error {
	captcha, err := in.SolveCaptcha("6LfCVLAUAAAAALFwwRnnCJ12DalriUGbj8FW_J39", in.Proxy)

	if err != nil {
		return err
	}

	payload := map[string]string{
		"captcha":         captcha.CaptchaKey,
		"emailOrUsername": in.Email,
		"flowId":          uuid.NewString(),
	}

	encoded, err := json.Marshal(payload)

	if err != nil {
		return err
	}

	request := client.Request("POST", "https://accounts.spotify.com/api/password/recovery", bytes.NewBuffer(encoded), map[string]string{
		"content-type": "application/json",
		"referer":      in.ResetURL,
		"x-csrf-token": in.CsrfToken,
		"accept":       "application/json",
	}, false, *in.Client)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok {
		return fmt.Errorf("could not reset password, Status Code: %v", request.StatusCode)
	}

	return nil
}

func (in *Instance) VerifyPasswordLink() error {
	payload := strings.NewReader(`{"token":"` + strings.Split(in.ResetURL, "#")[1] + `"}`)
	request := client.Request("POST", "https://accounts.spotify.com/api/password/token-verify", payload, map[string]string{
		"content-type": "application/json",
		"referer":      in.ResetURL,
		"x-csrf-token": in.CsrfToken,
		"accept":       "application/json",
	}, true, *in.Client)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok {
		return fmt.Errorf("could not verify reset link, Status Code: %v", request.StatusCode)
	}

	return nil
}

func (in *Instance) SetPasswordQueries() error {
	Csrf, err := func() (string, error) {
		request := client.Request("GET", in.ResetURL, nil, client.NoHeaders, true, *in.Client)

		if request.Error != nil {
			return "", request.Error
		}

		if !request.Ok {
			return "", fmt.Errorf("could not get csrf, Status Code: %v", request.Request.StatusCode)
		}

		csrf := generator.ParseJsonString(request.Body, "csrf")

		return csrf, nil
	}()

	if err != nil {
		return err
	}

	in.CsrfToken = Csrf

	if err := in.VerifyPasswordLink(); err != nil {
		return err
	}

	return nil
}

func (in *Instance) GetNewCsrf(payload []byte) error {
	request := client.Request("POST", "https://accounts.spotify.com/api/password/reset", bytes.NewBuffer(payload), client.NoHeaders, true, *in.Client)

	if request.Error != nil {
		return request.Error
	}

	in.CsrfToken = request.Request.Header.Get("x-csrf-token")

	return nil
}

func (in *Instance) UpdateNewPassword(password string) error {
	token := strings.Split(in.ResetURL, "#")[1]

	capToken, err := in.SolveCaptcha("6LfCVLAUAAAAALFwwRnnCJ12DalriUGbj8FW_J39", in.Proxy)

	if err != nil {
		return err
	}

	payload := map[string]string{
		"captcha":  capToken.CaptchaKey,
		"password": password,
		"token":    token,
	}

	encoded, err := json.Marshal(payload)

	if err != nil {
		return err
	}

	err = in.GetNewCsrf(encoded)

	if err != nil {
		return err
	}

	request := client.Request("POST", "https://accounts.spotify.com/api/password/reset", bytes.NewBuffer(encoded), client.NoHeaders, true, *in.Client)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok {
		return fmt.Errorf("could not update new password, Status Code: %v", request.StatusCode)
	}

	return nil
}

func (in *Instance) ResetPassword() error {
	err := in.GetSession()

	if err != nil {
		return err
	}

	err = in.SendPasswordReset()

	if err != nil {
		return err
	}

	resetLink, err := in.GetLink(120)

	if err != nil {
		return err
	}

	in.ResetURL = resetLink

	if in.NewPassword == "" {
		in.SetPassword()
	}

	err = in.SetPasswordQueries()

	if err != nil {
		return err
	}

	return in.UpdateNewPassword(in.NewPassword)
}
