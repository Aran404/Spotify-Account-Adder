package types

type Session struct {
	Accounts []JsonTags
}

type JsonTags struct {
	Email           string `json:"email"`
	SpotifyPassword string `json:"spotify_password"`
	Proxy           string `json:"proxy,omitempty"`
	EmailPassword   string `json:"email_password,omitempty"`
	UserID          string `json:"user_id,omitempty"`
	Cookies         string `json:"cookies,omitempty"`
}

type StockResponse struct {
	YearAccountStock  int   `json:"account_year_stock"`
	MonthAccountStock int   `json:"account_month_stock"`
	YearSlotStock     int32 `json:"slot_year_stock"`
	MonthSlotStock    int32 `json:"slot_month_stock"`
}

type Config struct {
	Generator struct {
		UseAlternateProxyOnCaptcha string `json:"use_alternate_proxy_on_captcha"`
		CustomPassword             string `json:"custom_password"`
		PasswordSuffix             string `json:"password_suffix"`
		DisplayName                string `json:"display_name"`
		DisplayNameSuffix          string `json:"display_name_suffix"`
		UseHotmailbox              bool   `json:"use_hotmailbox"`
		RetryFails                 bool   `json:"retry_fails"`
	} `json:"generator"`
	Captcha struct {
		MaxRetries int    `json:"max_retries"`
		APIKey     string `json:"api_key"`
	} `json:"captcha"`
	PasswordReset struct {
		MaxRetries     int    `json:"max_retries"`
		CustomPassword string `json:"custom_password"`
		PasswordSuffix string `json:"password_suffix"`
	} `json:"password_reset"`
	Hotmailbox struct {
		APIKey string `json:"api_key"`
		Domain string `json:"domain"`
	} `json:"hotmailbox"`
	Adder struct {
		VerboseLogs    bool   `json:"verbose_logs"`
		MonthProductID string `json:"month_product_id"`
		YearProductID  string `json:"year_product_id"`
	} `json:"adder"`
	Sellix struct {
		Authorization string `json:"authorization"`
		WebhookSecret string `json:"webhook_secret"`
		XMerchant     string `json:"x-merchant"`
	} `json:"sellix"`
	General struct {
		TestBinds bool `json:"test_binds"`
	} `json:"general"`
	Ocr struct {
		APIKey                     string `json:"apiKey"`
		RetriesOnGetOcr            int    `json:"retries_on_get_ocr"`
		RetriesOnGetValidOcrOutput int    `json:"retries_on_get_valid_ocr_output"`
	} `json:"ocr"`
}
