package login

import (
	client "Telegram/Core/Client"
	types "Telegram/Core/Types"
	"fmt"
	"strings"
	"sync"
)

func NewLoginInstace(email, password, apiKey, captchaProxy string, captchaRetries int, mutex *sync.Mutex, loginProxy string) (*Instance, error) {
	c := client.NewOptions()
	c.SetNewCookieJar()
	c.SetTimeout(60)

	if loginProxy != "" {
		c.SetProxy("http://" + loginProxy)
	}

	httpClient, err := c.NewClient()

	if err != nil {
		return nil, err
	}

	if strings.Contains(loginProxy, "@") {
		subs := strings.Split(loginProxy, "@")
		loginProxy = fmt.Sprintf("%v:%v", subs[1], subs[0])
	}

	client := &client.Client{HttpClient: *httpClient}

	return &Instance{
		Email:          email,
		Password:       password,
		CaptchaKey:     apiKey,
		CaptchaRetries: captchaRetries,
		LoginProxy:     loginProxy,
		CaptchaProxy:   captchaProxy,
		Client:         client,
		Mutex:          mutex,
	}, nil
}

func (in *Instance) SaveSession() error {
	in.Client.CloseIdleConnections()

	dump := &client.SavedCookies{
		JsonPath: "Output/instances.json",
		Mutex:    in.Mutex,
		JsonPayload: &types.JsonTags{
			Email:           in.Email,
			SpotifyPassword: in.Password,
			EmailPassword:   GetEmailPassword(in.Email),
			Proxy:           in.Client.GetProxy(),
			UserID:          in.UserID,
		},
	}

	if err := in.Client.SaveAllCookies(dump); err != nil {
		return err
	}

	return nil
}

func SetupLoginInstance(config *types.Config, email, pass, loginProxy string, mutex *sync.Mutex) (*Instance, error) {
	instance, err := NewLoginInstace(email, pass, config.Captcha.APIKey, config.Generator.UseAlternateProxyOnCaptcha, config.Captcha.MaxRetries, mutex, loginProxy)

	if err != nil {
		return nil, err
	}

	err = instance.Login()

	if err != nil {
		return nil, err
	}

	return instance, nil
}
