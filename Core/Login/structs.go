package login

import (
	client "Telegram/Core/Client"
	"sync"
)

type Instance struct {
	Email, Password string
	LoginProxy      string
	CaptchaProxy    string
	Client          *client.Client
	FlowId          string
	Csrf            string
	CaptchaKey      string
	UserID          string
	CaptchaRetries  int
	Mutex           *sync.Mutex
	HasPremium      bool
}

type GetPlanInfo struct {
	Plan struct {
		Description any      `json:"description"`
		Benefits    []string `json:"benefits"`
		Name        string   `json:"name"`
		Overline    any      `json:"overline"`
		InfoHref    string   `json:"infoHref"`
		InfoLabel   string   `json:"infoLabel"`
		Note        any      `json:"note"`
		ExpiryDate  any      `json:"expiryDate"`
		BrandingV2  struct {
			EncoreColorSetName         string `json:"encoreColorSetName"`
			FallbackEncoreColorSetName string `json:"fallbackEncoreColorSetName"`
			MainBrandingHexColor       string `json:"mainBrandingHexColor"`
		} `json:"brandingV2"`
	} `json:"plan"`
}
