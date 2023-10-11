package password

import (
	client "Telegram/Core/Client"
	generator "Telegram/Core/Generator"
	utils "Telegram/Core/Utils"
	"fmt"
	"strings"
)

func CreateNewPasswordInstance(email, password, proxy, apiKey string, captchaRetries int) (*Instance, error) {
	c := client.NewOptions()
	c.SetNewCookieJar()
	c.SetTimeout(60)

	if proxy != "" {
		c.SetProxy("http://" + proxy)
	}

	client, err := c.NewClient()

	if err != nil {
		return nil, err
	}

	if strings.Contains(proxy, "@") {
		subs := strings.Split(proxy, "@")
		proxy = fmt.Sprintf("%v:%v", subs[1], subs[0])
	}

	return &Instance{
		Email:          email,
		Password:       password,
		Proxy:          proxy,
		Client:         client,
		CaptchaKey:     apiKey,
		CaptchaRetries: captchaRetries,
	}, nil
}

type rFunc func(int) string

var (
	RandomPassword     rFunc = utils.RandStr
	RandomSuffix       rFunc = utils.RandNum
	RandomStringSuffix rFunc = utils.RandStr
)

func (in *Instance) SetPassword(s ...string) {
	var password string

	if len(s) >= 1 {
		if len(s[0]) <= 0 {
			in.NewPassword = RandomPassword(8)
		}
	}

	switch len(s) {
	case 0:
		password = RandomPassword(8)
	case 1:
		password = s[0]
	case 2:
		flag := s[1]

		suffix := generator.Suffix(flag)

		password = s[0] + suffix
	}

	in.NewPassword = password + "."
}
