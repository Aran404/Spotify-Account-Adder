package methods

import (
	login "Telegram/Core/Login"
	plan "Telegram/Core/PlanManager"
	utils "Telegram/Core/Utils"
	"strings"
)

func AddUserToPlan(email, password, country, stock string) error {
	var Proxy string

	pathToAccounts := func() string {
		if stock == "year" {
			return "Data/year_accounts.txt"
		}

		return "Data/month_accounts.txt"
	}()

	slotAccounts := utils.Readlines(pathToAccounts)

	if len(slotAccounts) <= 0 {
		return ErrorNoStock
	}

	account := slotAccounts[0]

	premAccountEmail, premAccountPassword := strings.Split(account, ":")[0], strings.Split(account, ":")[1]

	if len(Proxies.Data) > 0 {
		Proxy = Proxies.Next()
	}

	instance, err := login.SetupLoginInstance(Config, premAccountEmail, premAccountPassword, Proxy, Mutex)

	if err != nil {
		return err
	}

	wrapper := plan.NewWrapperInstance(*instance)

	if Config.Adder.VerboseLogs {
		wrapper.SetVerbose()
	}

	err = wrapper.NewUserInstance(email, password, Proxy, Mutex, Config)

	if err != nil {
		return err
	}

	err = wrapper.AddUserToPlan(country)

	if err != nil {
		return err
	}

	if wrapper.IsFull {
		utils.DeleteLine(pathToAccounts, premAccountEmail)
	}

	return nil
}
