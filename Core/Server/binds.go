package server

import (
	login "Telegram/Core/Login"
	methods "Telegram/Core/Methods"
	ocr "Telegram/Core/OCR"
	utils "Telegram/Core/Utils"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
)

var Test bool

func CheckStock(w http.ResponseWriter, r *http.Request) {
	if Test {
		w.WriteHeader(http.StatusOK)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Header().Add("Content-Type", "application/json")

	Response := methods.GetAllStock()

	encoded, err := json.Marshal(Response)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Write(encoded)
}

func GenerateAccounts(w http.ResponseWriter, r *http.Request) {
	if Test {
		w.WriteHeader(http.StatusOK)
		return
	}

	var (
		Payload  map[string]interface{}
		Success  int32
		Response = map[string][]string{}
	)

	if err := json.NewDecoder(r.Body).Decode(&Payload); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	amount := Payload["amount"].(int)

	methods.Generated = make([]string, 0)

	for i := 0; i < amount; i++ {
		methods.Wg.Add(1)

		go func() {
			defer methods.Wg.Done()

			methods.GenerateAccount(&Success)
		}()
	}

	methods.Wg.Wait()

	w.WriteHeader(http.StatusOK)
	w.Header().Add("Content-Type", "application/json")

	Response["accounts"] = methods.Generated

	encoded, err := json.Marshal(Response)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Write(encoded)
}

func ResetPassword(w http.ResponseWriter, r *http.Request) {
	if Test {
		w.WriteHeader(http.StatusOK)
		return
	}

	var Success int32
	needsResettings := utils.Readlines("Output/needs_resetting.txt")

	for _, v := range needsResettings {
		methods.Wg.Add(1)

		go func(combo string) {
			defer methods.Wg.Done()

			email := strings.Split(combo, ":")[1]

			emailPassword := login.GetEmailPassword(email)

			if emailPassword == "" {
				return
			}

			newCombo := methods.ResetPassword(email, emailPassword)

			if newCombo == "" {
				return
			}

			atomic.AddInt32(&Success, 1)
			utils.DeleteLine("Output/saved_accounts.txt", email)
			utils.AppendLine("Output/saved_accounts.txt", fmt.Sprintf("%v|%v:%v", newCombo, email, emailPassword), methods.Mutex)
			utils.DeleteLine("Output/needs_resetting.txt", email)
		}(v)
	}

	methods.Wg.Wait()

	response := map[string]any{
		"success": Success,
		"fails":   len(needsResettings) - int(Success),
	}

	w.WriteHeader(http.StatusOK)
	w.Header().Add("Content-Type", "application/json")

	encoded, err := json.Marshal(response)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Write(encoded)
}

func UpgradeAccount(w http.ResponseWriter, r *http.Request) {
	if Test {
		w.WriteHeader(http.StatusOK)
		return
	}

	var (
		Payload map[string]interface{}
	)

	if err := json.NewDecoder(r.Body).Decode(&Payload); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	Email := Payload["email"].(string)
	Password := Payload["password"].(string)
	UpgradeType := strings.ToLower(Payload["type"].(string))

	if UpgradeType != "year" && UpgradeType != "month" {
		http.Error(w, "Upgrade type is a literal <Year|Month>.", http.StatusBadRequest)
		return
	}

	if err := methods.AddUserToPlan(Email, Password, "TR", UpgradeType); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func KickFromPlan(w http.ResponseWriter, r *http.Request) {
	if Test {
		w.WriteHeader(http.StatusOK)
		return
	}

	var (
		Payload map[string]interface{}
	)

	if err := json.NewDecoder(r.Body).Decode(&Payload); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	UserEmail := Payload["user_email"].(string)
	HostEmail := Payload["host_email"].(string)

	if err := methods.RemoveUserFromPlan(context.Background(), UserEmail, HostEmail); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func AddVCCToStock(w http.ResponseWriter, r *http.Request) {
	if Test {
		w.WriteHeader(http.StatusOK)
		return
	}

	var (
		Payload map[string][]string
		Wg      = &sync.WaitGroup{}
	)

	if err := json.NewDecoder(r.Body).Decode(&Payload); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	for _, Encoded := range Payload["base64_encoded_image"] {
		Wg.Add(1)

		go func(enc string) {
			defer Wg.Done()

			var Output string

			client := ocr.NewOCRClient(enc, methods.Config.Ocr.APIKey)

			for i := 0; i < methods.Config.Ocr.RetriesOnGetValidOcrOutput; i++ {
				text := client.ConvertImageToAscii()

				Output = client.Parse(text)

				if len(Output) == 25 {
					break
				}
			}

			utils.AppendLine("Output/vccs.txt", Output, methods.Mutex)
		}(Encoded)
	}

	Wg.Wait()

	w.WriteHeader(http.StatusNoContent)
}
