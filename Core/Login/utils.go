package login

import (
	utils "Telegram/Core/Utils"
	"regexp"
	"strings"

	http "github.com/bogdanfinn/fhttp"
)

func GetCookie(cookies []*http.Cookie, s string) string {
	for _, cookie := range cookies {
		if cookie.Name == s {
			return cookie.Value
		}
	}

	return ""
}

func GetEmailPassword(email string) string {
	allAccounts := utils.Readlines("Output/saved_accounts.txt")

	for _, v := range allAccounts {
		if strings.Contains(v, email) && strings.Contains(v, "|") {
			return strings.Split(strings.Split(v, "|")[1], ":")[1]
		}
	}

	return ""
}

func GetUserID(text []byte) string {
	pattern := `"id"\s*:\s*"([^"]+)"`

	re := regexp.MustCompile(pattern)

	matches := re.FindAllStringSubmatch(string(text), -1)

	if len(matches) >= 3 {
		return matches[2][1]
	}

	return ""
}

// func ConvertCookiesToString(cookieMap map[string][]*http.Cookie) string {
// 	var cookieStrings []string

// 	for _, cookies := range cookieMap {
// 		for _, cookie := range cookies {
// 			cookieStrings = append(cookieStrings, cookie.Name+"="+cookie.Value+";")
// 		}
// 	}

// 	return strings.Join(cookieStrings, " ")
// }

// func (in *Instance) GetCookies() string {
// 	cookieString := ConvertCookiesToString(in.Client.GetCookieJar().GetAllCookies())

// 	cookieString = strings.ReplaceAll(cookieString, "sp_tr=false", "sp_tr=true")
// 	cookieString = strings.ReplaceAll(cookieString, "ca-en", "tr-en")
// 	cookieString += `sp_landingref=https%3A%2F%2Faccounts.spotify.com%2F`

// 	return cookieString
// }
