package main

import (
	"database/sql"
	"log"
	"net/http"
	"user_managment_api/internal/handlers"
	"user_managment_api/internal/loggers"
	"user_managment_api/internal/repositories"
	"user_managment_api/internal/services"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// main
func main() {

	dsn := ""
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal("Can not open database")
	}

	var userRep repositories.UserRepository = repositories.NewUserSQLRepository(db)
	var accountRep repositories.AccountRepository = repositories.NewAccountSQLRepository(db)

	var userService services.UserService = services.NewClassicUserService(userRep)
	var accountService services.AccountService = services.NewClassicAccountService(accountRep)

	var userHandler handlers.UserHandler = *handlers.NewUserHandler(userService)
	var accountHandler handlers.AccountHandler = *handlers.NewAccountHandler(accountService)

	var logger loggers.Logger = loggers.NewFileLogger("logs", "log")
	verify := accountHandler.VerifyAuthorization

	http.HandleFunc("/account/auth", logger.LogFunc(accountHandler.GiveToken))
	http.HandleFunc("/users/add", logger.LogFunc(verify(userHandler.CreateUserHandler)))
	http.HandleFunc("/users/get/{id}", logger.LogFunc(verify(userHandler.GetUserByIdHandler)))
	http.HandleFunc("/users/redact", logger.LogFunc(verify(userHandler.UpdateUserHandler)))
	http.HandleFunc("/users/remove/{id}", logger.LogFunc(verify(userHandler.DeleteUserHandler)))
	http.HandleFunc("/users/find", logger.LogFunc(verify(userHandler.FindUsersHandler)))
}
