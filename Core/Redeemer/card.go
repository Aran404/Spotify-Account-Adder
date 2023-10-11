package redeemer

import (
	client "Telegram/Core/Client"
	generator "Telegram/Core/Generator"
	"fmt"
	"strings"
)

const (
	GraphQLUrl = `https://payments.braintree-api.com/graphql`
)

func (in *Instance) GetCVCToken() error {
	payload := strings.NewReader(fmt.Sprintf(`{"clientSdkMetadata":{"source":"client","integration":"custom","sessionId":"%v"},"query":"mutation TokenizeCreditCard($input: TokenizeCreditCardInput!) {   tokenizeCreditCard(input: $input) {     token     creditCard {       bin       brandCode       last4       binData {         prepaid         healthcare         debit         durbinRegulated         commercial         payroll         issuingBank         countryOfIssuance         productId       }     }   } }","variables":{"input":{"creditCard":{"cvv":"%v"},"options":{"validate":false}}},"operationName":"TokenizeCreditCard"}`, in.SessionID, in.CardCVC))

	request := client.Request("POST", GraphQLUrl, payload, GraphQLHeaders, false, in.Client)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok {
		return fmt.Errorf("could not get CVC token, Status Code: %v, Body: %v", request.StatusCode, string(request.Body))
	}

	in.CVVToken = generator.ParseJsonString(request.Body, "token")

	return nil
}

func (in *Instance) GetCVCAuthToken() error {
	payload := strings.NewReader(fmt.Sprintf(`{"clientSdkMetadata":{"source":"client","integration":"custom","sessionId":"%v"},"query":"mutation TokenizeCreditCard($input: TokenizeCreditCardInput!) {   tokenizeCreditCard(input: $input) {     token     creditCard {       bin       brandCode       last4       binData {         prepaid         healthcare         debit         durbinRegulated         commercial         payroll         issuingBank         countryOfIssuance         productId       }     }   } }","variables":{"input":{"creditCard":{"cvv":"%v"},"options":{"validate":false}}},"operationName":"TokenizeCreditCard"}`, in.SessionID, in.CardCVC))

	request := client.Request("POST", GraphQLUrl, payload, GraphQLHeaders, false, in.Client)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok {
		return fmt.Errorf("could not get CVC token, Status Code: %v, Body: %v", request.StatusCode, string(request.Body))
	}

	in.CVVAuthToken = generator.ParseJsonString(request.Body, "token")

	return nil
}

func (in *Instance) GetCardToken() error {
	payload := strings.NewReader(fmt.Sprintf(`{"clientSdkMetadata":{"source":"client","integration":"custom","sessionId":"%v"},"query":"mutation TokenizeCreditCard($input: TokenizeCreditCardInput!) {   tokenizeCreditCard(input: $input) {     token     creditCard {       bin       brandCode       last4       binData {         prepaid         healthcare         debit         durbinRegulated         commercial         payroll         issuingBank         countryOfIssuance         productId       }     }   } }","variables":{"input":{"creditCard":{"number":"%v","expirationMonth":"%v","expirationYear":"%v","cvv":"%v"},"options":{"validate":false}}},"operationName":"TokenizeCreditCard"}`, in.SessionID, in.CardNumber, in.CardExpiryMonth, in.CardExpiryYear, in.CardCVC))

	request := client.Request("POST", GraphQLUrl, payload, GraphQLHeaders, false, in.Client)

	if request.Error != nil {
		return request.Error
	}

	if !request.Ok {
		return fmt.Errorf("could not get CVC token, Status Code: %v, Body: %v", request.StatusCode, string(request.Body))
	}

	in.CardToken = generator.ParseJsonString(request.Body, "token")

	return nil
}

