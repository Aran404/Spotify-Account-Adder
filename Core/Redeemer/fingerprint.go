package redeemer

import (
	client "Telegram/Core/Client"
	generator "Telegram/Core/Generator"
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

func (in *Instance) GetPublishKey() error {
	url := `https://www.spotify.com/api/payment-sdk/v2/data/?paymentProviderIds=billing_cards&country=TR&isPayment=true&clientName=premium-www-checkout&clientContext=premium-checkout&version=8.0.2&enableStoredPaymentDetails=true&showStoredPaymentDetails=false`

	request := client.Request("GET", url, nil, SpRequestID(), true, in.Client)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok {
		return fmt.Errorf("could not get publish key, Status Code: %v, Body: %v", request.StatusCode, string(request.Body))
	}

	in.PublishKey = generator.ParseJsonString(request.Body, "publish_key")
	in.CSRFToken = request.Request.Header.Get("x-csrf-token")

	return nil
}

func (in *Instance) GetDigitalRiver() error {
	url := fmt.Sprintf(`https://api.ebanxpay.com/fingerprint/?publicIntegrationKey=%v&country=br`, in.PublishKey)

	request := client.Request("GET", url, nil, EbanxPayHeaders, true, in.Client)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok {
		return fmt.Errorf("could not get digital river, Status Code: %v, Body: %v", request.StatusCode, string(request.Body))
	}

	in.DigitalRiver = generator.ParseJsonString(request.Body, "ebanx_session_id")

	return nil
}

func (in *Instance) GetDeviceHash() error {
	var buf [16]byte

	_, err := rand.Read(buf[:])

	if err != nil {
		return err
	}

	buf[6] = (buf[6] & 0x0f) | 0x40 
	buf[8] = (buf[8] & 0x3f) | 0x80
	uuid := make([]byte, 36)
	hex.Encode(uuid[0:8], buf[0:4])
	uuid[8] = '-'
	hex.Encode(uuid[9:13], buf[4:6])
	uuid[13] = '-'
	hex.Encode(uuid[14:18], buf[6:8])
	uuid[18] = '-'
	hex.Encode(uuid[19:23], buf[8:10])
	uuid[23] = '-'
	hex.Encode(uuid[24:], buf[10:])

	in.RJS = "rjs-" + string(uuid)

	return nil
}
