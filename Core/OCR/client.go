package ocr

import "net/http"

const (
	BaseUrl = "https://api.ocr.space/parse/image"
)

func NewOCRClient(image, apiKey string) *Instance {
	return &Instance{
		Client:  http.DefaultClient,
		Encoded: image,
		ApiKey:  apiKey,
	}
}
