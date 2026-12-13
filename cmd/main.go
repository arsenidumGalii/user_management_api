package main

import (
	"custom_http_api/internal/handlers"
	"custom_http_api/internal/loggers"
	"custom_http_api/internal/model"
	"custom_http_api/internal/repositories"
	"custom_http_api/internal/services"
	"net/http"
	"time"
)

// main
func main() {
	mh := new(handlers.MainHandler)
	mh.Serv = new(services.Service)
	mh.Serv.UserRep = new(repositories.MapRepository)
	mh.Serv.UserRep.InitStorage()
	mh.Serv.RoleRep = new(repositories.MapRepository)
	mh.Serv.RoleRep.InitStorage()

	demo_admin := model.NewAdmin("admin", "123")
	mh.Serv.RoleRep.CreateRow(demo_admin)
	demo_guest := model.NewGuest("guest", "123")
	mh.Serv.RoleRep.CreateRow(demo_guest)

	logger := new(loggers.FileLogger)
	logger.LogDirOpen("logs")
	logger.LogFileOpen("log", time.Now().Nanosecond())
	defer logger.Close()

	verify := mh.CheckAuthorization

	http.HandleFunc("/users/auth", logger.LogFunc(mh.GiveToken))
	http.HandleFunc("/users", logger.LogFunc(verify(mh.CreateUserHandler)))
	http.HandleFunc("/users/{id}", logger.LogFunc(verify(mh.GetUserByIdHandler)))
	http.HandleFunc("/users/delete/{id}", logger.LogFunc(verify(mh.DeleteUserHandler)))
	http.HandleFunc("/users/update", logger.LogFunc(verify(mh.UpdateUserHandler)))
	http.ListenAndServe(":8080", nil)
}
