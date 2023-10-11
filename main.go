package main

import (
	logger "Telegram/Core/Log"
	methods "Telegram/Core/Methods"
	server "Telegram/Core/Server"
)

func main() {
	methods.Init()

	go server.StartServer(50120)

	logger.LogInfo(logger.GetStackTrace(), "Server successfully started on port 50120. Accessible via http://localhost:50120/. ")

	if err := server.WaitForPort(); err != nil {
		logger.LogPanic(logger.GetStackTrace(), "Port did not open after 30 seconds.")
	}

	server.TestBinds()
}
