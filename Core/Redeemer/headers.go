package redeemer

import "github.com/google/uuid"

var (
	GraphQLHeaders map[string]string = map[string]string{
		"Accept":             "*/*",
		"Accept-Encoding":    "gzip, deflate, br",
		"Accept-Language":    "tr-TR,en;q=0.9",
		"Authorization":      "Bearer production_38xgtt8r_k66thkkxtpctwppq",
		"Braintree-Version":  "2018-05-10",
		"Connection":         "keep-alive",
		"Content-Type":       "application/json",
		"Host":               "payments.braintree-api.com",
		"Origin":             "https://pci.spotify.com",
		"Referer":            "https://pci.spotify.com/",
		"sec-ch-ua":          "\"Google Chrome\";v=\"112\", \"Not;A=Brand\";v=\"8\", \"Chromium\";v=\"112\"",
		"sec-ch-ua-mobile":   "?0",
		"sec-ch-ua-platform": "Windows",
		"Sec-Fetch-Dest":     "empty",
		"Sec-Fetch-Mode":     "cors",
		"Sec-Fetch-Site":     "cross-site",
		"User-Agent":         "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/112.0.0.0 Safari/537.36",
	}

	SpRequestID = func() map[string]string {
		return map[string]string{
			"sp-request-id": uuid.NewString(),
		}
	}

	EbanxPayHeaders map[string]string = map[string]string{
		"Accept":             "*/*",
		"Accept-Encoding":    "gzip, deflate, br",
		"Accept-Language":    "tr-TR,en;q=0.9",
		"Connection":         "keep-alive",
		"Host":               "api.ebanxpay.com",
		"Origin":             "https://www.spotify.com",
		"Referer":            "https://www.spotify.com/",
		"sec-ch-ua":          "\"Google Chrome\";v=\"112\", \"Not;A=Brand\";v=\"8\", \"Chromium\";v=\"112\"",
		"sec-ch-ua-mobile":   "?0",
		"sec-ch-ua-platform": "Windows",
		"Sec-Fetch-Dest":     "empty",
		"Sec-Fetch-Mode":     "cors",
		"Sec-Fetch-Site":     "cross-site",
		"User-Agent":         "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/112.0.0.0 Safari/537.36",
	}

	SpotifyAuthHeaders map[string]string = map[string]string{
		"Accept":             "*/*",
		"Accept-Encoding":    "gzip, deflate, br",
		"Accept-Language":    "tr-TR,en;q=0.9",
		"Connection":         "keep-alive",
		"Content-Type":       "application/json",
		"Host":               "www.spotify.com",
		"Locales":            "tr_TR,tr,tr",
		"Origin":             "https://www.spotify.com",
		"Referer":            "https://www.spotify.com/tr-tr/purchase/offer/default-new-family-master-trial-1m/?marketing-campaign-id=q3_2023_eu_student_3mf&country=TR",
		"sec-ch-ua":          "\"Google Chrome\";v=\"112\", \"Not;A=Brand\";v=\"8\", \"Chromium\";v=\"112\"",
		"sec-ch-ua-mobile":   "?0",
		"sec-ch-ua-platform": "Windows",
		"Sec-Fetch-Dest":     "empty",
		"Sec-Fetch-Mode":     "cors",
		"Sec-Fetch-Site":     "same-origin",
		"sp-request-id":      SpRequestID()["sp-request-id"],
		"User-Agent":         "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/112.0.0.0 Safari/537.36",
		"X-CSRF-Token":       "",
	}
)
