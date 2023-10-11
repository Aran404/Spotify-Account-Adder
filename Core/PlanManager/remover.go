package wrapper

import (
	client "Telegram/Core/Client"
	generator "Telegram/Core/Generator"
	"fmt"
	"strings"
)

func (in *Instance) GetHomeHubCsrf() error {
	url := `https://www.spotify.com/tr-tr/family/home-hub/?e=p&member=undefined&darkMode=true`
	request := client.Request("GET", url, nil, client.NoHeaders, true, in.Client)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok {
		return fmt.Errorf("could not get Home-Hub CSRF, Status Code: %v, Body: %v", request.StatusCode, string(request.Body))
	}

	in.KickCsrf = generator.ParseJsonString(request.Body, `csrfToken`)

	return nil
}

func (in *Instance) RemoveFromPlan(userID string) error {
	url := `https://www.spotify.com/api/family/v1/family/member/` + userID

	request := client.Request("DELETE", url, strings.NewReader(`{"foo":"bar"}`), client.NoHeaders, true, in.Client, in.KickCsrf)

	if request.Error != nil {
		return request.Error
	}

	if request.StatusCode == 401 {
		in.KickCsrf = request.Request.Header.Get("x-csrf-token")

		return in.RemoveFromPlan(userID)
	}

	if !request.Ok {
		return fmt.Errorf("could not get remove user from plan, Status Code: %v, Body: %v", request.StatusCode, string(request.Body))
	}

	return nil
}
