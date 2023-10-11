package methods

import (
	types "Telegram/Core/Types"
	utils "Telegram/Core/Utils"
	"errors"
	"sync"
)

var (
	Config      *types.Config = &types.Config{}
	Proxies     *utils.Iterator
	Mutex                = &sync.Mutex{}
	Wg                   = &sync.WaitGroup{}
	Generated   []string = []string{}
	SavedEmails          = utils.Readlines("Output/full_access_emails.txt")
)

var (
	ErrorNoStock = errors.New("1004")
)

func Init() {
	utils.Clear()
	types.LoadJson("Data/Config.json", Config)
	go types.WaitForChanges(Config, "Data/Config.json")

	Proxies = utils.NewFromFile("Data/proxies.txt")

	utils.ShuffleArray(&Proxies.Data)
}
