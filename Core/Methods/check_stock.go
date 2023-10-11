package methods

import (
	logger "Telegram/Core/Log"
	login "Telegram/Core/Login"
	plan "Telegram/Core/PlanManager"
	types "Telegram/Core/Types"
	utils "Telegram/Core/Utils"
	"strings"
	"sync"
	"sync/atomic"
)

func GetSoloStock(path string) (n int32) {
	var Wg *sync.WaitGroup = &sync.WaitGroup{}

	accounts := utils.Readlines(path)

	for _, v := range accounts {
		var Proxy string

		Wg.Add(1)
		go func(acc string) {
			defer Wg.Done()

			premAccountEmail, premAccountPassword := strings.Split(acc, ":")[0], strings.Split(acc, ":")[1]

			if len(Proxies.Data) > 0 {
				Proxy = Proxies.Next()
			}

			instance, err := login.SetupLoginInstance(Config, premAccountEmail, premAccountPassword, Proxy, Mutex)

			if err != nil {
				logger.LogError(logger.GetStackTrace(), err.Error())
				return
			}

			wrapper := plan.NewWrapperInstance(*instance)

			stock, err := wrapper.GetStock()

			if err != nil {
				logger.LogError(logger.GetStackTrace(), err.Error())
				return
			}

			atomic.AddInt32(&n, stock)
		}(v)
	}

	Wg.Wait()

	return
}

func GetAllStock() (stock types.StockResponse) {
	stock.MonthAccountStock = len(utils.Readlines("Data/month_accounts.txt"))
	stock.YearAccountStock = len(utils.Readlines("Data/year_accounts.txt"))
	stock.MonthSlotStock = GetSoloStock("Data/month_accounts.txt")
	stock.YearSlotStock = GetSoloStock("Data/year_accounts.txt")

	return
}
