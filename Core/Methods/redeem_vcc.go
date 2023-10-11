package methods

import (
	login "Telegram/Core/Login"
	redeemer "Telegram/Core/Redeemer"
	"strings"
)

func RedeemVCC(email, password, card string) error {
	var Proxy string

	if len(Proxies.Data) > 0 {
		Proxy = Proxies.Next()
	}

	CardNumber, CardExpiryMonth, CardExpiryYear, CardCVC := strings.Split(card, ":")[0], strings.Split(card, ":")[1], strings.Split(card, ":")[2], strings.Split(card, ":")[3]

	instance, err := login.SetupLoginInstance(Config, email, password, Proxy, Mutex)

	if err != nil {
		return err
	}

	redeemClient := redeemer.NewRedeemerInstance(CardNumber, CardExpiryMonth, CardExpiryYear, CardCVC, instance)

	if err := redeemClient.Redeem(); err != nil {
		return err
	}

	return nil
}
