package redeemer

import (
	client "Telegram/Core/Client"
	"bytes"
	"fmt"
	"net/url"
	"strings"

	http "github.com/bogdanfinn/fhttp"
	"github.com/google/uuid"
)

func (in *Instance) GetCheckoutID() error {
	cookieURL, _ := url.Parse("https://www.spotify.com")

	if err := in.GetDeviceHash(); err != nil {
		return err
	}

	cookies := []*http.Cookie{
		{
			Name:   "payment-sdk-locales",
			Value:  "tr_TR%2Ctr%2Ctr",
			Domain: cookieURL.Host,
		},
		{
			Name:   "ravelinDeviceId",
			Value:  in.RJS,
			Domain: cookieURL.Host,
		},
		{
			Name:   "ravelinSessionId",
			Value:  fmt.Sprintf("%s:%s", in.RJS, uuid.NewString()),
			Domain: cookieURL.Host,
		},
	}

	in.Client.GetCookieJar().SetCookies(cookieURL, cookies)

	headers := SpotifyAuthHeaders
	headers["X-CSRF-Token"] = in.CSRFToken
	url := `https://www.spotify.com/api/payment-sdk/v2/create-checkout/?clientName=premium-www-checkout&clientContext=premium-checkout&version=8.0.2`
	payload := strings.NewReader(`{"country":"TR","offerUuid":"465f5e07-dbe5-4417-8bae-edc2ca3733f3","isChangeDetails":false,"providerId":"cards","cancelUrl":"https://www.spotify.com/tr-tr/purchase/offer/default-new-family-master-trial-1m/?marketing-campaign-id=q3_2023_eu_student_3mf&country=TR","returnUrl":"https://www.spotify.com/tr-tr/purchase/success/?offerUuid=465f5e07-dbe5-4417-8bae-edc2ca3733f3&offerId=new-family-master-trial-1m&orderReference={checkoutId}"}`)

	request := client.Request("POST", url, payload, headers, false, in.Client)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok {
		return fmt.Errorf("could not get digital river, Status Code: %v, Body: %v", request.StatusCode, string(request.Body))
	}

	in.CheckoutID = request.Json["checkoutId"].(string)
	in.CSRFToken = request.Request.Header.Get("x-csrf-token")

	return nil
}

func (in *Instance) GetCheckoutPayload() string {
	boundary := "------WebKitFormBoundaryH9fwrnyVzoAc5oNN"

	fields := map[string]string{
		"checkout.paymentProviderId":               "cards",
		"checkout.checkoutViewId":                  uuid.NewString(),
		"checkout.attemptId":                       uuid.NewString(),
		"checkout.flowId":                          uuid.NewString(),
		"checkout.checkoutId":                      in.CheckoutID,
		"checkout.browserInfo":                     `{"screenWidth":1920,"screenHeight":1080,"colorDepth":24,"userAgent":"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/117.0.0.0 Safari/537.36","timeZoneOffset":240,"language":"en-US","javaEnabled":false}`,
		"checkout.riskDeviceId":                    in.RJS,
		"checkout.vendorData[reusability_consent]": "true",
		"checkout.pci[token]":                      `[{"cvc":"` + in.CVVToken + `","cvcAuthentication":"` + in.CVVAuthToken + `","card":"` + in.CardToken + `","provider":"braintree"}]`,
		"checkout.pci[devicefps]":                  `{"adyen":"DpqwU4zEdN0050000000000000bsx09CX6tD00502715765WpYWiKzBGIiEMpzvxryBix7RX3az8002w7hYyfhAaY00000qZkTE00000nWGGLjCETHlgQ6OzVQDG:40","digitalriver":"` + in.DigitalRiver + `"}`,
	}

	var payload strings.Builder
	for key, value := range fields {
		payload.WriteString(boundary + "\r\n")
		payload.WriteString("Content-Disposition: form-data; name=\"" + key + "\"\r\n\r\n" + value + "\r\n")
	}
	payload.WriteString(boundary + "--\r\n")

	return payload.String()
}

func (in *Instance) Checkout() error {
	boundary, payload := "multipart/form-data; boundary=----WebKitFormBoundaryH9fwrnyVzoAc5oNN", in.GetCheckoutPayload()

	url := `https://www.spotify.com/api/payment-sdk/v2/prepare/?clientName=premium-www-checkout&clientContext=premium-checkout&version=8.0.2`

	headers := SpotifyAuthHeaders

	headers["X-CSRF-Token"] = in.CSRFToken
	headers["Content-Type"] = "multipart/form-data; boundary=----" + boundary

	request := client.Request("POST", url, bytes.NewBuffer([]byte(payload)), headers, false, in.Client)

	if request.Error != nil {
		return request.Error
	}

	fmt.Println(payload)
	fmt.Println(in.Client.GetCookieJar().GetAllCookies())

	if !request.Ok {
		return fmt.Errorf("could not get checkout, Status Code: %v, Body: %v", request.StatusCode, string(request.Body))
	}

	return nil
}
