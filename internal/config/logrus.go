package config

import (
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func NewLogger(v *viper.Viper) *logrus.Logger {
	log := logrus.New()
	level := v.GetInt("app.log_level")
	if level == 0 {
		level = 4 // Default to Info level
	}
	log.SetLevel(logrus.Level(level))
	return log
}
