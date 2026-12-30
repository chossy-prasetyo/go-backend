package test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"

	"go-contact/user"
)

const registerBody = `{"username":"chossy","password":"chossy","name":"Chossy"}`

func TestUserRegisterSuccess(t *testing.T) {
	cleanTestData(t)
	status, body := call[user.TokenResponse](t, "POST", "/api/users", "", registerBody)
	assert.Equal(t, http.StatusCreated, status)
	assert.NotEmpty(t, body.Data.Token)
}

func TestUserRegisterRequestNotSent(t *testing.T) {
	cleanTestData(t)
	status, body := call[any](t, "POST", "/api/users", "", "")
	assert.Equal(t, http.StatusBadRequest, status)
	assert.NotEmpty(t, body.Errors)
}

func TestUserRegisterRequestInvalid(t *testing.T) {
	cleanTestData(t)
	status, body := call[any](t, "POST", "/api/users", "", `{"username":"","password":"","name":""}`)
	assert.Equal(t, http.StatusBadRequest, status)
	assert.NotEmpty(t, body.Errors)
}

func TestUserRegisterUsernameAlreadyRegistered(t *testing.T) {
	cleanTestData(t)
	status, first := call[user.TokenResponse](t, "POST", "/api/users", "", registerBody)
	assert.Equal(t, http.StatusCreated, status)
	assert.NotEmpty(t, first.Data.Token)

	status, second := call[any](t, "POST", "/api/users", "", registerBody)
	assert.Equal(t, http.StatusBadRequest, status)
	assert.NotEmpty(t, second.Errors)
}

func TestUserLoginSuccess(t *testing.T) {
	createTestUser(t)
	status, body := call[user.TokenResponse](t, "POST", "/api/users/login", "", `{"username":"chossy","password":"chossy"}`)
	assert.Equal(t, http.StatusOK, status)
	assert.NotEmpty(t, body.Data.Token)
}

func TestUserLoginRequestNotSent(t *testing.T) {
	createTestUser(t)
	status, body := call[any](t, "POST", "/api/users/login", "", "")
	assert.Equal(t, http.StatusBadRequest, status)
	assert.NotEmpty(t, body.Errors)
}

func TestUserLoginRequestInvalid(t *testing.T) {
	createTestUser(t)
	status, body := call[any](t, "POST", "/api/users/login", "", `{"username":"","password":""}`)
	assert.Equal(t, http.StatusBadRequest, status)
	assert.NotEmpty(t, body.Errors)
}

func TestUserLoginWrongUsername(t *testing.T) {
	createTestUser(t)
	status, body := call[any](t, "POST", "/api/users/login", "", `{"username":"salah","password":"chossy"}`)
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.NotEmpty(t, body.Errors)
}

func TestUserLoginWrongPassword(t *testing.T) {
	createTestUser(t)
	status, body := call[any](t, "POST", "/api/users/login", "", `{"username":"chossy","password":"salah"}`)
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.NotEmpty(t, body.Errors)
}

func TestUserGetCurrentSuccess(t *testing.T) {
	createTestUser(t)
	status, body := call[user.Response](t, "GET", "/api/users/current", testToken, "")
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, testUsername, body.Data.Username)
	assert.Equal(t, "Chossy", body.Data.Name)
}

func TestUserGetCurrentTokenNotSent(t *testing.T) {
	createTestUser(t)
	status, body := call[any](t, "GET", "/api/users/current", "", "")
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.NotEmpty(t, body.Errors)
}

func TestUserGetCurrentUnauthorized(t *testing.T) {
	createTestUser(t)
	status, body := call[any](t, "GET", "/api/users/current", "salah", "")
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.NotEmpty(t, body.Errors)
}

func TestUserUpdateNameAndPassword(t *testing.T) {
	createTestUser(t)
	status, body := call[user.Response](t, "PATCH", "/api/users/current", testToken, `{"name":"Aulia","password":"aulia"}`)
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, testUsername, body.Data.Username)
	assert.Equal(t, "Aulia", body.Data.Name)
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(getTestUser(t).Password), []byte("aulia")))
}

func TestUserUpdateName(t *testing.T) {
	createTestUser(t)
	status, body := call[user.Response](t, "PATCH", "/api/users/current", testToken, `{"name":"Aulia"}`)
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, testUsername, body.Data.Username)
	assert.Equal(t, "Aulia", body.Data.Name)
}

func TestUserUpdatePassword(t *testing.T) {
	createTestUser(t)
	status, body := call[user.Response](t, "PATCH", "/api/users/current", testToken, `{"password":"prasetyo"}`)
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, testUsername, body.Data.Username)
	assert.Equal(t, "Chossy", body.Data.Name)
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(getTestUser(t).Password), []byte("prasetyo")))
}

func TestUserUpdateUnauthorized(t *testing.T) {
	createTestUser(t)
	status, body := call[any](t, "PATCH", "/api/users/current", "salah", "")
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.NotEmpty(t, body.Errors)
}

func TestUserLogoutSuccess(t *testing.T) {
	createTestUser(t)
	status, body := call[string](t, "DELETE", "/api/users/logout", testToken, "")
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, "OK", body.Data)
	assert.Nil(t, getTestUser(t).Token)
}

func TestUserLogoutUnauthorized(t *testing.T) {
	createTestUser(t)
	status, body := call[any](t, "DELETE", "/api/users/logout", "salah", "")
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.NotEmpty(t, body.Errors)
}
