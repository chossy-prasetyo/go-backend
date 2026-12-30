package test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"go-contact/address"
	"go-contact/app"
	"go-contact/contact"
	"go-contact/helper"
	"go-contact/user"
)

var (
	db      *gorm.DB
	handler http.Handler
)

var setupOnce sync.Once

func setupTest(t *testing.T) {

	t.Helper()

	setupOnce.Do(func() {

		require.NoError(t, os.Chdir(".."))

		config, err := app.LoadConfig()
		require.NoError(t, err)

		db, err = app.NewDB(config)
		require.NoError(t, err)

		handler = app.NewServer(config, db).Handler
	})

	require.NotNil(t, handler, "setup gagal, lihat error test pertama")
}

type result[T any] struct {
	Data   T             `json:"data"`
	Errors string        `json:"errors"`
	Paging helper.Paging `json:"paging"`
}

func call[T any](t *testing.T, method, path, token, body string) (int, result[T]) {

	setupTest(t)

	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}

	request := httptest.NewRequest(method, path, reader)
	if token != "" {
		request.Header.Set("Authorization", token)
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	var response result[T]
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
	return recorder.Code, response
}

const (
	testUsername = "chossy"
	testToken    = "token"
)

func text(value string) *string { return &value }

func removeTestData(t *testing.T) {

	t.Helper()
	setupTest(t)
	require.NoError(t, db.Exec("DELETE FROM addresses WHERE contact_id IN (SELECT id FROM contacts WHERE username = ?)", testUsername).Error)
	require.NoError(t, db.Where("username = ?", testUsername).Delete(&contact.Contact{}).Error)
	require.NoError(t, db.Where("username = ?", testUsername).Delete(&user.User{}).Error)
}

func cleanTestData(t *testing.T) {

	t.Helper()
	removeTestData(t)
	t.Cleanup(func() { removeTestData(t) })
}

func createTestUser(t *testing.T) {

	t.Helper()
	cleanTestData(t)

	hash, err := bcrypt.GenerateFromPassword([]byte("chossy"), bcrypt.DefaultCost)
	require.NoError(t, err)
	require.NoError(t, db.Create(&user.User{
		Username: testUsername,
		Password: string(hash),
		Name:     "Chossy",
		Token:    text(testToken),
	}).Error)
}

func getTestUser(t *testing.T) user.User {

	t.Helper()
	var found user.User
	require.NoError(t, db.Where("username = ?", testUsername).Take(&found).Error)
	return found
}

func createTestContact(t *testing.T) contact.Contact {

	t.Helper()
	created := contact.Contact{
		FirstName: "Chossy",
		LastName:  text("Aulia"),
		Email:     text("chossy@gmail.com"),
		Phone:     text("123456789098"),
		Username:  testUsername,
	}

	require.NoError(t, db.Create(&created).Error)
	return created
}

func createManyTestContacts(t *testing.T) {

	t.Helper()

	for i := 1; i <= 15; i++ {

		require.NoError(t, db.Create(&contact.Contact{
			FirstName: fmt.Sprintf("Chossy %d", i),
			LastName:  text(fmt.Sprintf("Aulia %d", i)),
			Email:     text(fmt.Sprintf("chossy%d@gmail.com", i)),
			Phone:     text(fmt.Sprintf("1234567890%d", i)),
			Username:  testUsername,
		}).Error)
	}
}

func createTestAddress(t *testing.T, contactID int) address.Address {

	t.Helper()
	created := address.Address{
		Street:     text("Jl. Muara Bangkahulu"),
		City:       "Bengkulu",
		Province:   "Bengkulu",
		Country:    "Indonesia",
		PostalCode: text("123456"),
		ContactID:  contactID,
	}

	require.NoError(t, db.Create(&created).Error)
	return created
}

func count(t *testing.T, model any, id int) int64 {

	t.Helper()
	var total int64
	require.NoError(t, db.Model(model).Where("id = ?", id).Count(&total).Error)
	return total
}
