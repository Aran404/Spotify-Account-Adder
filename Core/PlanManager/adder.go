package wrapper

import (
	client "Telegram/Core/Client"
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

func (in *Instance) GetAddressID() error {
	payload := strings.NewReader(fmt.Sprintf(`{"address":"%v","country":"%v","sessionToken":"%v"}`, in.Plan.Address, in.Country, in.SessionToken))
	url := "https://www.spotify.com/api/family/v1/family/address/autocomplete/"

	request := client.Request("POST", url, payload, map[string]string{
		"Content-Type": "application/json",
	}, true, in.Client)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok {
		return fmt.Errorf("could not get Address ID, Status Code: %v, Body: %v", request.StatusCode, string(request.Body))
	}

	var Response AutocompleteAddresses

	if err := json.NewDecoder(bytes.NewBuffer(request.Body)).Decode(&Response); err != nil {
		return err
	}

	for _, v := range Response.Addresses {
		if v.Address == in.Plan.Address {
			in.Plan.PlaceID = v.PlaceID
		}
	}

	return nil
}

func (in *Instance) VerifyAddress() error {
	payload := strings.NewReader(fmt.Sprintf(`{"address":"%v","placeId":"%v","isMaster":"%v"}`, in.Plan.Address, in.Plan.PlaceID, false))
	url := "https://www.spotify.com/api/family/v1/family/address/verify/"

	request := client.Request("POST", url, payload, map[string]string{
		"Content-Type": "application/json",
	}, true, in.Client)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok {
		return fmt.Errorf("could not verify address, Status Code: %v, Error: %v", request.StatusCode, request.Json["error"])
	}

	return nil
}

func (in *Instance) JoinPlan() error {
	payload := strings.NewReader(fmt.Sprintf(`{"address":"%v","placeId":"%v","inviteToken":"%v"}`, in.Plan.Address, in.Plan.PlaceID, in.Plan.InviteToken))
	url := "https://www.spotify.com/api/family/v1/family/member/"

	request := client.Request("POST", url, payload, map[string]string{
		"Content-Type": "application/json",
		"X-Csrf-Token": in.U.Csrf,
	}, true, in.U.Client)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok {
		return fmt.Errorf("could not add user to plan, Status Code: %v, Error: %v", request.StatusCode, request.Json["error"])
	}

	return nil
}
