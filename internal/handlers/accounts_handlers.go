package handlers

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
	"user_managment_api/internal/services"
)

func NewAccountHandler(accountService services.AccountService) *AccountHandler {
	AccountHandler := new(AccountHandler)
	AccountHandler.accountService = accountService
	return AccountHandler
}

type TokenHeader struct {
	AlgorithmCodingName string `json:"algorithm_coding"`
	TypeToken           string `json:"type"`
}

type TokenData struct {
	AccountID      int       `json:"account_id"`
	CanRead        bool      `json:"can_read"`
	CanWrite       bool      `json:"can_write"`
	GiveDate       time.Time `json:"give_date"`
	ExpirationDate time.Time `json:"exp_date"`
}

// структура токена
type Token struct {
	Header TokenHeader `json:"header"`
	Data   TokenData   `json:"data"`
	Sign   string      `json:"sign"`
}

func makeSign(byteHeader []byte, byteData []byte, secret []byte) string {
	mac := hmac.New(sha256.New, secret)
	sep := []byte{'.'}
	mac.Write(bytes.Join([][]byte{byteHeader, byteData}, sep))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (ah *AccountHandler) GiveToken(rw http.ResponseWriter, req *http.Request) error {
	type AuthRequest struct {
		Login    string
		Password string
	}

	authRequest := new(AuthRequest)

	err := json.NewDecoder(req.Body).Decode(authRequest)

	if err != nil {
		err = fmt.Errorf("Failing reject body: %w", err)
		http.Error(rw, err.Error(), 400)
		return err
	}

	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()

	account, err := ah.accountService.AuthorizeAccount(ctx, authRequest.Login, authRequest.Password)

	if err != nil {
		err = fmt.Errorf("Failing authorize account: %w", err)
		http.Error(rw, err.Error(), 401)
		return nil
	}

	token := new(Token)

	token.Header.TypeToken = ah.typeToken
	token.Header.AlgorithmCodingName = ah.algorithmCodingName

	byteHeader, _ := json.Marshal(token.Header)

	token.Data.AccountID = account.ID
	token.Data.CanRead = account.CanRead
	token.Data.CanWrite = account.CanWrite
	token.Data.GiveDate = time.Now()
	token.Data.ExpirationDate = token.Data.GiveDate.Add(30 * time.Minute)

	byteData, _ := json.Marshal(token.Data)

	token.Sign = makeSign(byteHeader, byteData, ah.secret)

	res, _ := json.Marshal(token)

	rw.Header().Add("Content-Type", "application/json")
	rw.WriteHeader(200)
	rw.Write(res)
	return nil
}

func (ah *AccountHandler) VerifyAuthorization(handleFunc func(http.ResponseWriter, *http.Request) error) func(http.ResponseWriter, *http.Request) error {
	return func(rw http.ResponseWriter, req *http.Request) error {

		rawAuthorizationHeader := req.Header.Get("Authorization")

		authorizationHeader := strings.Split(rawAuthorizationHeader, " ")

		if len(authorizationHeader) != 2 {
			err := fmt.Errorf("failed authorization: %w", ErrExpiredToken)
			http.Error(rw, err.Error(), 401)
			return err
		}

		if !strings.EqualFold(authorizationHeader[0], "Bearer") {
			err := fmt.Errorf("failed authorization: %w", ErrExpiredToken)
			http.Error(rw, err.Error(), 401)
			return err
		}

		sign := authorizationHeader[1]

		token := new(Token)

		err := json.NewDecoder(req.Body).Decode(token)

		if err != nil {
			err = fmt.Errorf("Failing reject body: %w", err)
			http.Error(rw, err.Error(), 400)
			return err
		}

		if !strings.EqualFold(token.Header.AlgorithmCodingName, ah.algorithmCodingName) {
			err = fmt.Errorf("failed authorization: %w", ErrExpiredToken)
			http.Error(rw, err.Error(), 401)
			return err
		}

		if token.Data.ExpirationDate.After(time.Now()) {
			err = fmt.Errorf("failed authorization: %w", ErrExpiredToken)
			http.Error(rw, err.Error(), 401)
			return err
		}

		byteHeader, _ := json.Marshal(token.Header)
		byteData, _ := json.Marshal(token.Data)

		realSign := makeSign(byteHeader, byteData, ah.secret)

		if sign != realSign {
			err = fmt.Errorf("failed authorization: %w", ErrExpiredToken)
			http.Error(rw, err.Error(), 401)
			return err
		}

		type AccountData struct {
			AccountID int
			CanRead   bool
			CanWrite  bool
		}

		req.WithContext(context.WithValue(req.Context(), "account_data", AccountData{
			token.Data.AccountID,
			token.Data.CanRead,
			token.Data.CanWrite,
		}))

		err = handleFunc(rw, req)
		return err
	}
}
