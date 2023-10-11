package wrapper

import (
	logger "Telegram/Core/Log"
	login "Telegram/Core/Login"
	types "Telegram/Core/Types"
	"sync"

	"github.com/google/uuid"
)

func NewWrapperInstance(planInstance login.Instance) *Instance {
	in := new(Instance)

	in.Instance = planInstance
	in.Stock = -1

	return in
}

func (in *Instance) NewUserInstance(userEmail, userPassword, proxy string, mutex *sync.Mutex, config *types.Config) error {
	in.UserEmail = userEmail
	in.UserPassword = userPassword
	in.SessionToken = uuid.NewString()

	instance, err := login.SetupLoginInstance(config, userEmail, userPassword, proxy, mutex)

	if err != nil {
		return err
	}

	in.U = instance

	return nil
}

func (in *Instance) SetVerbose() {
	in.Verbose = true
}

func (in *Instance) Log(stacktrace string, format string, content ...interface{}) {
	if in.Verbose {
		logger.LogInfo(stacktrace, format, content...)
	}
}
