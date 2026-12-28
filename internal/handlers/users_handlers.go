package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// слой обработчиков CRUD для пользователй
func (uh *UserHandler) CreateUserHandler(rw http.ResponseWriter, req *http.Request) error {

	if req.Method != "POST" {
		message := fmt.Sprintf("Uncorrect method: %s, wanted: POST", req.Method)
		http.Error(rw, message, 405)
		return ErrWrongRequest
	}

	newUser := new(User)

	err := json.NewDecoder(req.Body).Decode(newUser)

	if err != nil {
		err = fmt.Errorf("Failing reject body: %w", err)
		http.Error(rw, err.Error(), 400)
		return err
	}

	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()

	err = uh.userService.AddUser(ctx, *newUser)

	if err != nil {
		err = fmt.Errorf("Failing create user: %w", err)
		http.Error(rw, err.Error(), 422)
		return err
	}

	rw.WriteHeader(201)
	return nil
}

func (uh *UserHandler) GetUserByIdHandler(rw http.ResponseWriter, req *http.Request) error {

	if req.Method != "GET" {
		message := fmt.Sprintf("Uncorrect method: %s, wanted: POST", req.Method)
		http.Error(rw, message, 405)
		return ErrWrongRequest
	}

	id, err := strconv.Atoi(req.PathValue("id"))

	if err != nil {
		err = fmt.Errorf("Failing reject id: %w", err)
		http.Error(rw, err.Error(), 400)
		return err
	}

	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()
	getUser, err := uh.userService.GetUser(ctx, id)

	if err != nil {
		err = fmt.Errorf("Failing get user: %w", err)
		http.Error(rw, err.Error(), 404)
		return err
	}

	res, err := json.Marshal(getUser)

	if err != nil {
		err = fmt.Errorf("Internal error: %s", err)
		http.Error(rw, err.Error(), 500)
		return err
	}

	rw.Header().Add("Content-Type", "application/json")
	rw.WriteHeader(200)
	rw.Write(res)
	return nil
}

func (uh *UserHandler) UpdateUserHandler(rw http.ResponseWriter, req *http.Request) error {

	if req.Method != "PUT" {
		message := fmt.Sprintf("Uncorrect method: %s, wanted: POST", req.Method)
		http.Error(rw, message, 405)
		return ErrWrongRequest
	}

	type UpdateToken struct {
		UserID           int        `json:"id"`
		UpdateUserFilter UserFilter `json:"user_filter"`
	}

	token := new(UpdateToken)

	err := json.NewDecoder(req.Body).Decode(token)

	if err != nil {
		err = fmt.Errorf("Failing reject body: %w", err)
		http.Error(rw, err.Error(), 400)
		return err
	}

	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()

	err = uh.userService.RedactUser(ctx, token.UserID, token.UpdateUserFilter)

	if err != nil {
		err = fmt.Errorf("Failing update user: %w", err)
		http.Error(rw, err.Error(), 422)
		return err
	}
	rw.WriteHeader(204)
	return nil
}

func (uh *UserHandler) DeleteUserHandler(rw http.ResponseWriter, req *http.Request) error {

	if req.Method != "DELETE" {
		message := fmt.Sprintf("Uncorrect method: %s, wanted: POST", req.Method)
		http.Error(rw, message, 405)
		return ErrWrongRequest
	}

	id, err := strconv.Atoi(req.PathValue("id"))

	if err != nil {
		err = fmt.Errorf("Failing reject id: %w", err)
		http.Error(rw, err.Error(), 400)
		return err
	}

	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()
	err = uh.userService.RemoveUser(ctx, id)

	if err != nil {
		err = fmt.Errorf("Failing delete user: %w", err)
		http.Error(rw, err.Error(), 409)
		return err
	}

	rw.WriteHeader(204)
	return nil
}

func (uh *UserHandler) FindUsersHandler(rw http.ResponseWriter, req *http.Request) error {

	userFilter := new(UserFilter)
	err := json.NewDecoder(req.Body).Decode(userFilter)

	if err != nil {
		err = fmt.Errorf("Failing reject body: %w", err)
		http.Error(rw, err.Error(), 400)
		return err
	}

	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()

	users, err := uh.userService.FindUsers(ctx, *userFilter)

	if err != nil {
		err = fmt.Errorf("Failing find users: %w", err)
		http.Error(rw, err.Error(), 422)
		return err
	}

	res, err := json.Marshal(users)

	if err != nil {
		err = fmt.Errorf("Internal error: %s", err)
		http.Error(rw, err.Error(), 500)
		return err
	}

	rw.Header().Add("Content-Type", "application/json")
	rw.Write(res)
	rw.WriteHeader(200)
	return nil
}
