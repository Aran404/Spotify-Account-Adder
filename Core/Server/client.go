package server

import (
	logger "Telegram/Core/Log"
	methods "Telegram/Core/Methods"
	sellix "Telegram/Core/Sellix"
	"errors"
	"fmt"
	"net"
	"net/http"
	"reflect"
	"runtime"
	"strings"
	"time"
)

var (
	Port  int
	Binds = []func(http.ResponseWriter, *http.Request){
		CheckStock,
		UpgradeAccount,
		KickFromPlan,
		GenerateAccounts,
		ResetPassword,
	}
)

func GetFunctionName(temp interface{}) string {
	strs := strings.Split((runtime.FuncForPC(reflect.ValueOf(temp).Pointer()).Name()), ".")
	return strs[len(strs)-1]
}

func StartServer(port int) {
	Port = port

	SetBinds()
	StartSellixListener()

	err := http.ListenAndServe(fmt.Sprintf(":%d", port), nil)

	logger.LogPanic(logger.GetStackTrace(), "Server ran into an error while listening, Error: %v", err)
}

func SetBinds() {
	for _, bind := range Binds {
		http.HandleFunc(fmt.Sprintf("/%v", GetFunctionName(bind)), bind)

		url := fmt.Sprintf("http://localhost:%d/%s", Port, GetFunctionName(bind))

		logger.LogInfo(logger.GetStackTrace(), "Successfully Binded: %v", url)
	}
}

func StartSellixListener() {
	instance := sellix.NewSellixClient(methods.Config.Sellix.Authorization, methods.Config.Sellix.XMerchant, methods.Config.Sellix.WebhookSecret)

	http.HandleFunc("/Sellix", instance.Listener)
}

func WaitForPort() error {
	start := time.Now()

	for {
		conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", "localhost", Port), time.Second*2)

		if err == nil {
			conn.Close()
			return nil
		}

		if time.Since(start) > time.Duration(time.Second*30) {
			return errors.New("")
		}

		time.Sleep(time.Second)
	}
}

func TestBinds() {
	defer func() {
		Test = false
	}()

	for _, bind := range Binds {
		if methods.Config.General.TestBinds {
			Test = true

			url := fmt.Sprintf("http://localhost:%d/%s", Port, GetFunctionName(bind))

			start := time.Now()

			resp, err := http.DefaultClient.Get(url)

			if err != nil {
				logger.LogError(logger.GetStackTrace(), "Could not GET [%v]. Error: %v", url, err)
				continue
			}

			if resp.StatusCode == http.StatusOK {
				logger.LogInfo(logger.GetStackTrace(), "%v is up and running. Time Taken: %v.", url, time.Since(start))
			} else {
				logger.LogError(logger.GetStackTrace(), "%v is down. Time Taken: %v. Status Code: %v.", url, time.Since(start), resp.StatusCode)
			}
		}
	}
}
