package login

import (
	"errors"
)

var (
	ErrorInvalidCredentials = errors.New("1001")
	ErrorInvalidCookies     = errors.New("1002")
)
