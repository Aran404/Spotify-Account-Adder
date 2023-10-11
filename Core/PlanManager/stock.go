package wrapper

import (
	client "Telegram/Core/Client"
	"bytes"
	"encoding/json"
	"fmt"
)

func (in *Instance) GetStock() (int32, error) {
	if in.Stock != -1 {
		return in.Stock, nil
	}

	stock, err := in.GetAmountOfUsersOnPlan()

	if err != nil {
		return -1, err
	}

	if stock == 0 {
		return stock, nil
	}

	slotsAvailable := (6 - stock)

	in.Stock = slotsAvailable

	return slotsAvailable, nil
}

func (in *Instance) GetAmountOfUsersOnPlan() (int32, error) {
	request := client.Request("GET", "https://www.spotify.com/api/family/v1/family/home/", nil, map[string]string{}, true, in.Client)

	if request.Error != nil {
		return -1, request.Error
	}

	if !request.Ok {
		return -1, fmt.Errorf("could not get /home, Error: %v", request.Error)
	}

	var Response SpotifyHub

	if err := json.NewDecoder(bytes.NewBuffer(request.Body)).Decode(&Response); err != nil {
		return -1, err
	}

	in.Plan.Address = Response.Address
	in.Plan.MembersAmount = len(Response.Members)
	in.Plan.InviteToken = Response.InviteToken

	return int32(in.Plan.MembersAmount), nil
}
