package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

// слой обработчиков CRUD для пользователй
func (mh MainHandler) CreateUserHandler(rw http.ResponseWriter, req *http.Request) error {
	var (
		err     error
		newUser User
		message string
	)

	if req.Method != "POST" {
		message = fmt.Sprintf("Uncorrect method: %s, wanted: POST\n", req.Method)
		http.Error(rw, message, 405)
		return ErrWrongRequest
	}

	err = json.NewDecoder(req.Body).Decode(&newUser)

	if err != nil {
		err = fmt.Errorf("Failing reject body: %w\n", err)
		http.Error(rw, err.Error(), 400)
		return err
	}

	err = mh.Serv.CreateUser(&newUser)

	if err != nil {
		err = fmt.Errorf("Failing create user: %w\n", err)
		http.Error(rw, err.Error(), 422)
		return err
	}

	rw.WriteHeader(201)
	return nil
}

func (mh MainHandler) UpdateUserHandler(rw http.ResponseWriter, req *http.Request) error {
	var (
		err     error
		updUser User
		message string
	)

	if req.Method != "PUT" {
		message = fmt.Sprintf("Uncorrect method: %s, wanted: POST\n", req.Method)
		http.Error(rw, message, 405)
		return ErrWrongRequest
	}

	err = json.NewDecoder(req.Body).Decode(&updUser)

	if err != nil {
		err = fmt.Errorf("Failing reject body: %w\n", err)
		http.Error(rw, err.Error(), 400)
		return err
	}

	err = mh.Serv.UpdateUser(&updUser)

	if err != nil {
		err = fmt.Errorf("Failing update user: %w\n", err)
		http.Error(rw, err.Error(), 422)
		return err
	}
	rw.WriteHeader(204)
	return nil
}

func (mh MainHandler) GetUserByIdHandler(rw http.ResponseWriter, req *http.Request) error {
	var (
		id       int
		err      error
		res      []byte
		findUser *User
		message  string
	)

	if req.Method != "GET" {
		message = fmt.Sprintf("Uncorrect method: %s, wanted: POST\n", req.Method)
		http.Error(rw, message, 405)
		return ErrWrongRequest
	}

	id, err = strconv.Atoi(req.PathValue("id"))

	if err != nil {
		err = fmt.Errorf("Failing reject id: %w\n", err)
		http.Error(rw, err.Error(), 400)
		return err
	}

	findUser, err = mh.Serv.GetUserById(id)

	if err != nil {
		err = fmt.Errorf("Failing get user: %w\n", err)
		http.Error(rw, err.Error(), 404)
		return err
	}

	res, err = json.Marshal(findUser)

	if err != nil {
		err = fmt.Errorf("Internal error: %s\n", err)
		http.Error(rw, err.Error(), 500)
		return err
	}

	rw.Header().Add("Content-Type", "application/json")
	rw.WriteHeader(200)
	rw.Write(append(res, '\n'))
	return nil
}

func (mh MainHandler) DeleteUserHandler(rw http.ResponseWriter, req *http.Request) error {
	var (
		err     error
		id      int
		message string
	)

	if req.Method != "DELETE" {
		message = fmt.Sprintf("Uncorrect method: %s, wanted: POST\n", req.Method)
		http.Error(rw, message, 405)
		return ErrWrongRequest
	}

	id, err = strconv.Atoi(req.PathValue("id"))

	if err != nil {
		err = fmt.Errorf("Failing reject id: %w\n", err)
		http.Error(rw, err.Error(), 400)
		return err
	}

	err = mh.Serv.DeleteUser(id)

	if err != nil {
		err = fmt.Errorf("Failing delete user: %w\n", err)
		http.Error(rw, err.Error(), 409)
		return err
	}

	rw.WriteHeader(204)
	return nil
}
