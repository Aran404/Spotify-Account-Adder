package wrapper

import (
	client "Telegram/Core/Client"
	generator "Telegram/Core/Generator"
	logger "Telegram/Core/Log"
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

func (in *Instance) GetAdidCookie() error {
	url := `https://pixel.spotify.com/v2/sync?ce=1&pp=`

	request := client.Request("GET", url, nil, client.NoHeaders, true, in.U.Client)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok {
		return fmt.Errorf("could not overview, Status Code: %v", request.StatusCode)
	}

	return nil
}

func (in *Instance) GetInitCsrf() error {
	url := `https://www.spotify.com/tr-tr/account/profile/`

	request := client.Request("GET", url, nil, map[string]string{}, true, in.U.Client)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok {
		return fmt.Errorf("could not get user profile [/account], Error: %v", request.Error)
	}

	in.U.Csrf = generator.ParseJsonString(request.Body, "csrfToken")

	return nil
}

func (in *Instance) GetUserProfile() error {
	url := "https://www.spotify.com/api/account-settings/v1/profile"

	request := client.Request("GET", url, nil, map[string]string{
		"host":    "www.spotify.com",
		"referer": "https://www.spotify.com/tr-en/account/overview/",
	}, true, in.U.Client)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok {
		return fmt.Errorf("could not get user profile, Error: %v", request.Error)
	}

	var Response ProfileInfo

	if err := json.NewDecoder(bytes.NewBuffer(request.Body)).Decode(&Response); err != nil {
		return err
	}

	in.User = &Response
	in.U.Csrf = request.Request.Header.Get("X-Csrf-Token")

	return nil
}

func (in *Instance) ChangeUserRegion(abbreviatedCountry string) error {
	abbreviatedCountry = strings.ToUpper(abbreviatedCountry)

	in.Country = abbreviatedCountry

	if in.User.Profile.Country == abbreviatedCountry {
		return nil
	}

	url := "https://www.spotify.com/api/account-settings/v1/profile"

	payload := strings.NewReader(fmt.Sprintf(`{"profile":{"email":"%s","gender":"%s","birthdate":"%s","country":"%s"}}`, in.User.Profile.Email, in.User.Profile.Gender, in.User.Profile.Birthdate, abbreviatedCountry))

	request := client.Request("PUT", url, payload, map[string]string{}, false, in.U.Client, in.U.Csrf)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok {
		return fmt.Errorf("could not change user region, Status Code: %v, Body: %v", request.StatusCode, string(request.Body))
	}

	return nil
}

func (in *Instance) AddUserToPlan(country string) error {
	if !in.HasPremium {
		return ErrorPlanFree
	}

	if in.Stock == -1 {
		_, err := in.GetStock()

		if err != nil {
			return err
		}
	}

	if in.Stock == 0 {
		return ErrorPlanFull
	}

	if err := in.GetAdidCookie(); err != nil {
		return err
	}

	in.Log(logger.GetStackTrace(), "Successfully got Additional Cookies.")

	if err := in.GetInitCsrf(); err != nil {
		return err
	}

	in.Log(logger.GetStackTrace(), "Successfully got Region CSRF.")

	if err := in.GetUserProfile(); err != nil {
		return err
	}

	in.Log(logger.GetStackTrace(), "Successfully got Users Profile Information.")

	if err := in.ChangeUserRegion(country); err != nil {
		return err
	}

	in.Log(logger.GetStackTrace(), "Successfully Changed User's Region.")

	if err := in.GetAddressID(); err != nil {
		return err
	}

	in.Log(logger.GetStackTrace(), "Successfully Got Address ID")

	if err := in.VerifyAddress(); err != nil {
		return err
	}

	in.Log(logger.GetStackTrace(), "Successfully Verified Address")

	if err := in.JoinPlan(); err != nil {
		return err
	}

	in.Log(logger.GetStackTrace(), "Successfully Joined Plan.")

	in.Stock--

	if in.Stock == 0 {
		in.IsFull = true
	}

	return nil
}
