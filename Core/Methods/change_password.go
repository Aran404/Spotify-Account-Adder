package methods

import (
	logger "Telegram/Core/Log"
	password "Telegram/Core/Password"
	utils "Telegram/Core/Utils"
)

func ResetPassword(email, pass string) string {
	var Proxy string

	if len(Proxies.Data) > 0 {
		Proxy = Proxies.Next()
	}

	instance, err := password.CreateNewPasswordInstance(email, pass, Proxy, Config.Captcha.APIKey, Config.Captcha.MaxRetries)

	if err != nil {
		logger.LogError(logger.GetStackTrace(), "Could not create a new generator instance, Error: %v", err.Error())
		return ""
	}

	instance.SetPassword(Config.PasswordReset.CustomPassword, Config.PasswordReset.PasswordSuffix)

	err = instance.ResetPassword()

	if err != nil {
		logger.LogError(logger.GetStackTrace(), "Could not reset password, Error: %v", err.Error())
		return ""
	}

	logger.LogInfo(logger.GetStackTrace(), "Successfully reset password, Email: %v >> [%v -> %v]", instance.Email, instance.Password, instance.NewPassword)
	utils.DeleteLine("Output/saved_accounts.txt", instance.Email)
	utils.AppendLine("Output/saved_accounts.txt", instance.Email+":"+instance.NewPassword, Mutex)

	return instance.Email + ":" + instance.NewPassword
}
