package configs

type AddConfig struct {
	Mysql struct {
		Host     string
		Port     int
		User     string
		Password string
		Database string
	}

	Redis struct {
		Host     string
		Port     int
		Password string
		Database int
	}
	AilPay struct {
		AppId      string
		PrivateKey string
		NotifyUrl  string
		ReturnUrl  string
	}
}
