package methods

import (
	client "Telegram/Core/Client"
	login "Telegram/Core/Login"
	plan "Telegram/Core/PlanManager"
	"context"
	"time"
)

func RemoveUserFromPlan(ctx context.Context, email string, hostEmail string) error {
	var (
		UserID                  string
		PremEmail, PremPassword string
		Proxy                   string
	)

	ctx, cancel := context.WithTimeout(ctx, time.Duration(5)*time.Minute)
	defer cancel()

	sessions, err := client.GetAllSessions("Output/instances.json")

	if err != nil {
		return err
	}

	for _, v := range sessions.Accounts {
		if v.Email == email {
			UserID = v.UserID
		}
	}

	for _, v := range sessions.Accounts {
		if v.Email == hostEmail {
			PremEmail = v.Email
			PremPassword = v.SpotifyPassword
		}
	}

	if len(Proxies.Data) > 0 {
		Proxy = Proxies.Next()
	}

	instance, err := login.SetupLoginInstance(Config, PremEmail, PremPassword, Proxy, Mutex)

	if err != nil {
		return err
	}

	wrapper := plan.NewWrapperInstance(*instance)

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		if err := wrapper.RemoveFromPlan(UserID); err != nil {
			return err
		}
	}

	return nil
}
