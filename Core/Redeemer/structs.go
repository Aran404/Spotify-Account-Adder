package redeemer

import (
	login "Telegram/Core/Login"
)

type Instance struct {
	*login.Instance
	CardNumber      string
	CardExpiryMonth string
	CardExpiryYear  string
	CardCVC         string
	SessionID       string
	CVVToken        string
	CVVAuthToken    string
	CardToken       string
	PublishKey      string
	DigitalRiver    string
	CSRFToken       string
	CheckoutID      string
	RJS             string
}
