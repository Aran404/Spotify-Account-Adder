package sellix

import (
	log "Telegram/Core/Log"
	methods "Telegram/Core/Methods"
	utils "Telegram/Core/Utils"
	"bytes"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
)

var Mutex = &sync.Mutex{}

func LogHTTPError(w http.ResponseWriter, err string, status int) {
	log.LogError(log.GetStackTrace(), err)

	http.Error(w, err, status)
}

func (in *Instance) IsAuthorized(signature string, payload []byte) bool {
	secret := []byte(in.WebhookSecret)

	hash := hmac.New(sha512.New, secret)

	hash.Write(payload)

	realSig := hex.EncodeToString(hash.Sum(nil))

	return realSig == signature
}

func (in *Instance) Listener(w http.ResponseWriter, r *http.Request) {
	var Type string

	payload, err := io.ReadAll(r.Body)

	if err != nil {
		LogHTTPError(w, fmt.Sprintf("Could not read payload, Error: %v", err), http.StatusBadRequest)
		return
	}

	if !in.IsAuthorized(r.Header.Get("x-sellix-signature"), payload) {
		LogHTTPError(w, "You do not have access to this resource.", http.StatusUnauthorized)
		return
	}

	if r.Header.Get("X-Sellix-Event") != "order:created" {
		LogHTTPError(w, "You do not have access to this resource.", http.StatusUnauthorized)
		return
	}

	var Payload *Order

	if err := json.NewDecoder(bytes.NewBuffer(payload)).Decode(&Payload); err != nil {
		LogHTTPError(w, fmt.Sprintf("Could not decode JSON payload. Error: %v", err), http.StatusInternalServerError)
		return
	}

	switch Payload.ProductID {
	case methods.Config.Adder.MonthProductID:
		Type = "month"
	case methods.Config.Adder.YearProductID:
		Type = "year"
	default:
		LogHTTPError(w, "Product ID is not listed in valid products.", http.StatusBadRequest)
		return
	}

	utils.AppendLine("Output/invoices.txt", Payload.Uniqid, Mutex)

	if err := methods.AddUserToPlan(Payload.CustomFields.Email, Payload.CustomFields.Password, "TR", Type); err != nil {
		LogHTTPError(w, fmt.Sprintf("Could not add user to plan. Error: %v", err), http.StatusInternalServerError)
		return
	}

	log.LogInfo(log.GetStackTrace(), "Successfully added user to plan. Combo: [%v:%v]", Payload.CustomFields.Email, methods.Config.PasswordReset)
}
