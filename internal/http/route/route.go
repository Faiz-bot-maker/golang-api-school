package route

import (
	"golang-school/internal/http"

	"github.com/gorilla/mux"
)

type RouteConfig struct {
	Router            *mux.Router
	StudentController *http.StudentController
}

func (route *RouteConfig) Setup() {
	api := route.Router.PathPrefix("/api/v1/").Subrouter()

	api.HandleFunc("/students", route.StudentController.Create).Methods("POST")
	api.HandleFunc("/students", route.StudentController.List).Methods("GET")
	api.HandleFunc("/students/{id}", route.StudentController.Get).Methods("GET")
	api.HandleFunc("/students/{id}", route.StudentController.Update).Methods("PUT")
	api.HandleFunc("/students/{id}", route.StudentController.Delete).Methods("DELETE")
}
