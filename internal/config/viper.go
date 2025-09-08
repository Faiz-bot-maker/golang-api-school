package config

import "github.com/spf13/viper"

func NewViper() *viper.Viper {
	v := viper.New()
	v.SetConfigFile("config.yaml")
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		// fallback, hanya env
	}

	return v
}
