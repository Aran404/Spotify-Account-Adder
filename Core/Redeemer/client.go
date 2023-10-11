package redeemer

import login "Telegram/Core/Login"

func NewRedeemerInstance(cardNumber, cardExpiryMonth, cardExpiryYear, cardCVC string, session *login.Instance) *Instance {
	return &Instance{
		CardNumber:      cardNumber,
		CardExpiryMonth: cardExpiryMonth,
		CardExpiryYear:  cardExpiryYear,
		CardCVC:         cardCVC,
		Instance:        session,
	}
}

func (in *Instance) Redeem() error {
	if err := in.GetPublishKey(); err != nil {
		return err
	}

	if err := in.GetCVCToken(); err != nil {
		return err
	}

	if err := in.GetCVCAuthToken(); err != nil {
		return err
	}

	if err := in.GetCardToken(); err != nil {
		return err
	}

	if err := in.GetDigitalRiver(); err != nil {
		return err
	}

	if err := in.GetCheckoutID(); err != nil {
		return err
	}

	if err := in.Checkout(); err != nil {
		return err
	}

	return nil
}
