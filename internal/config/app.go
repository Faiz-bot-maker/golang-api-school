package config

import (
	httpDelivery "golang-school/internal/http"
	"golang-school/internal/http/middleware"
	"golang-school/internal/http/route"
	"golang-school/internal/repository"
	"golang-school/internal/usecase"

	"github.com/go-playground/validator/v10"
	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	Router   *mux.Router
	DB       *gorm.DB
	Log      *logrus.Logger
	Validate *validator.Validate
	Config   *viper.Viper
}

func Bootstrap(b *BootstrapConfig) {
	if b.Config.GetString("app.env") == "production" {
		b.Router.Use(middleware.AuthMiddleware)
	}

	// AutoMigrate opsional:
	// kalau tabel sudah ada → matikan
	// kalau tabel belum ada → aktifkan
	// _ = b.DB.AutoMigrate(&entity.Student{})

	studentRepo := repository.NewStudentRepository(b.DB)
	studentUC := usecase.NewStudentUsecase(studentRepo, b.Validate)
	studentController := httpDelivery.NewStudentController(studentUC)

	rc := &route.RouteConfig{
		Router:            b.Router,
		StudentController: studentController,
	}
	rc.Setup()
}
