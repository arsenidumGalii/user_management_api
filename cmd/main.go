package main

import (
	"net/http"
	"time"
	"user_managment_api/internal/handlers"
	"user_managment_api/internal/loggers"
	"user_managment_api/internal/model"
	"user_managment_api/internal/repositories"
	"user_managment_api/internal/services"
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
