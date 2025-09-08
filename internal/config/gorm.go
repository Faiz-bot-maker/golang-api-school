package config

import (
	"fmt"

	"github.com/glebarez/sqlite"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func NewDatabase(v *viper.Viper, log *logrus.Logger) *gorm.DB {
	driver := v.GetString("database.driver")
	var db *gorm.DB
	var err error

	switch driver {
	case "mysql":
		username := v.GetString("database.username")
		password := v.GetString("database.password")
		host := v.GetString("database.host")
		port := v.GetString("database.port")
		dbName := v.GetString("database.database")

		dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			username, password, host, port, dbName,
		)
		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	case "sqlite":
		dbPath := v.GetString("database.database")
		if dbPath == "" {
			dbPath = "app.db"
		}
		db, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	default:
		// default to sqlite if unspecified
		dbPath := v.GetString("database.database")
		if dbPath == "" {
			dbPath = "app.db"
		}
		db, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	}

	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	return db
}
