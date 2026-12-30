package app

import (
	"errors"
	"io/fs"

	"github.com/spf13/viper"
)

type Config struct {
	Port   string
	DbConn string
}

func LoadConfig() (Config, error) {

	v := viper.New()
	v.SetConfigFile("config.env")
	v.SetConfigType("env")
	v.AutomaticEnv()
	v.SetDefault("APP_PORT", "3000")

	err := v.ReadInConfig()
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, err
	}

	config := Config{
		Port:   v.GetString("APP_PORT"),
		DbConn: v.GetString("DATABASE_CONN"),
	}

	if config.DbConn == "" {
		return Config{}, errors.New("DATABASE_CONN is required")
	}

	return config, nil
}
