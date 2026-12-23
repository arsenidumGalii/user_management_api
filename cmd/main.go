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

	userRep := new(repositories.MapRepository)
	roleRep := new(repositories.MapRepository)
	userRep.InitStorage()
	roleRep.InitStorage()

	demo_admin := model.NewAdmin("admin", "123")
	roleRep.CreateRow(demo_admin)
	demo_guest := model.NewGuest("guest", "123")
	roleRep.CreateRow(demo_guest)

	service := services.NewService(userRep, roleRep)
	mh := handlers.NewMainHandler(service)

	logger := new(loggers.FileLogger)
	logger.LogDirOpen("logs")
	logger.LogFileOpen("log", time.Now().Nanosecond())
	defer logger.Close()

	verify := mh.CheckAuthorization

	http.HandleFunc("POST /users/auth", logger.LogFunc(mh.GiveToken))
	http.HandleFunc("POST /users", logger.LogFunc(verify(mh.CreateUserHandler)))
	http.HandleFunc("GET /users/{id}", logger.LogFunc(verify(mh.GetUserByIdHandler)))
	http.HandleFunc("DELETE /users/delete/{id}", logger.LogFunc(verify(mh.DeleteUserHandler)))
	http.HandleFunc("PUT /users/update", logger.LogFunc(verify(mh.UpdateUserHandler)))
	http.ListenAndServe(":8080", nil)
}
