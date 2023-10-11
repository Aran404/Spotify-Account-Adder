package password

import tls_client "github.com/bogdanfinn/tls-client"

type Instance struct {
	Email, Password string
	Client          *tls_client.HttpClient
	NewPassword     string
	Proxy           string
	ResetURL        string
	CsrfToken       string
	CaptchaKey      string
	CaptchaRetries  int
}
