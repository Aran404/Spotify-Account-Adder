package generator

import (
	utils "Telegram/Core/Utils"
	"fmt"
	"math/rand"
	"time"
)

var RandomDomain = func() string {
	rand.Seed(time.Now().UnixNano())

	domains := [...]string{
		"@gmail.com",
		"@outlook.com",
		"@hotmail.com",
		"@yahoo.com",
	}

	domain := domains[rand.Intn(len(domains))]

	return domain
}

func GetDob() string {
	year := rand.Intn(20) + 1980
	month, day := rand.Intn(8)+1, rand.Intn(8)+1

	return fmt.Sprintf("%d-0%d-0%d", year, month, day)
}

func RandomEmail() string {
	domain := RandomDomain()
	prefix := utils.RandStr(8)

	return prefix + domain
}

type rFunc func(int) string

var (
	RandomPassword     rFunc = utils.RandStr
	RandomDisplayName  rFunc = utils.RandStr
	RandomSuffix       rFunc = utils.RandNum
	RandomStringSuffix rFunc = utils.RandStr
)
