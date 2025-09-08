package config

import (
	"net/http"
	"time"

	"github.com/spf13/viper"
)

func NewServer(v *viper.Viper, handler http.Handler) *http.Server {
	readTimeout, _ := time.ParseDuration(v.GetString("server.read_timeout"))
	writeTimeout, _ := time.ParseDuration(v.GetString("server.write_timeout"))
	idleTimeout, _ := time.ParseDuration(v.GetString("server.idle_timeout"))

	return &http.Server{
		Addr:         ":" + v.GetString("server.port"),
		Handler:      handler,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
		IdleTimeout:  idleTimeout,
	}
}
