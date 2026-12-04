package config

import "os"

type Config struct {
	PostgresConnString string
	AccessSecretKey    string
	RefreshSecretKey   string
}

func FillConfig() *Config {

	ConnString := os.Getenv("AUTH_CONN_STRING")
	AccessSecretKey := os.Getenv("AccessSecretKey")
	RefreshSecretKey := os.Getenv("RefreshSecretKey")

	return &Config{
		PostgresConnString: ConnString,
		AccessSecretKey:    AccessSecretKey,
		RefreshSecretKey:   RefreshSecretKey,
	}

}
