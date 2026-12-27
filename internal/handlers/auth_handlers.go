package handlers

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
	"user_managment_api/internal/model"
)

type Role = model.Role

// структура токена
type Token struct {
	ID             int       `json:"id"`
	CanReading     bool      `json:"reading"`
	CanWriting     bool      `json:"writing"`
	GiveDate       time.Time `json:"give_date"`
	ExpirationDate time.Time `json:"exp_date"`
}

// обёртка для байтового представления токена
type ByteResponse struct {
	Response []byte `json:"response"`
}

// проверяет авторизован ли пользователь
func (mh *MainHandler) CheckAuthorization(handleFunc func(rw http.ResponseWriter, req *http.Request) error) func(rw http.ResponseWriter, req *http.Request) error {
	return func(rw http.ResponseWriter, req *http.Request) error {
		var (
			key      string
			rawToken []byte
			role     *Role
			token    Token
			err      error
		)
		key = strings.TrimPrefix(req.Header.Get("Authorization"), "Bearer ")

		rawToken, _ = base64.StdEncoding.DecodeString(key)

		err = json.Unmarshal(rawToken, &token)

		if err != nil {
			http.Error(rw, "Failed authorization: invalid token", 401)
			return ErrInvalidToken
		}

		if time.Now().After(token.ExpirationDate) {
			http.Error(rw, "Failed authorization: expired token", 401)
			return ErrExpiredToken
		}

		role, err = mh.Serv.GetRoleByID(token.ID)

		if err != nil {
			err = fmt.Errorf("Failing get user: %w\n", err)
			http.Error(rw, err.Error(), 404)
			return err
		}

		if role.CanReading != token.CanReading || role.CanWriting != token.CanWriting {
			http.Error(rw, "Failed authorization: forbidden action", 403)
			return ErrForbiddenAction
		}

		err = handleFunc(rw, req)
		return err
	}
}

// обработчик авторизации
func (mh MainHandler) GiveToken(rw http.ResponseWriter, req *http.Request) error {
	var (
		message  string
		token    Token
		authRole Role
		err      error
		res      []byte
		bres     *ByteResponse
	)

	if req.Method != "POST" {
		message = fmt.Sprintf("Uncorrect method: %s, wanted: POST\n", req.Method)
		http.Error(rw, message, 405)
		return ErrWrongRequest
	}

	err = json.NewDecoder(req.Body).Decode(&authRole)

	if err != nil {
		err = fmt.Errorf("Failing reject body: %w\n", err)
		http.Error(rw, err.Error(), 400)
		return err
	}

	token.ID = authRole.GetID()
	token.CanReading = authRole.CanReading
	token.CanWriting = authRole.CanWriting
	token.GiveDate = time.Now()
	token.ExpirationDate = token.GiveDate.Add(9e11)

	res, err = json.Marshal(token)

	if err != nil {
		err = fmt.Errorf("Internal error: %s\n", err)
		http.Error(rw, err.Error(), 500)
		return err
	}

	bres = new(ByteResponse)
	bres.Response = res

	res, err = json.Marshal(bres)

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
