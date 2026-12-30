package test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"go-contact/contact"
)

const contactBody = `{"first_name":"Aulia","last_name":"Chossy","email":"aulia@gmail.com","phone":"098765432123"}`

func contactPath(id int) string { return fmt.Sprintf("/api/contacts/%d", id) }

func assertContact(t *testing.T, data contact.Response) {
	t.Helper()
	assert.Equal(t, "Aulia", data.FirstName)
	assert.Equal(t, text("Chossy"), data.LastName)
	assert.Equal(t, text("aulia@gmail.com"), data.Email)
	assert.Equal(t, text("098765432123"), data.Phone)
}

func TestContactCreateSuccess(t *testing.T) {
	createTestUser(t)
	status, body := call[contact.Response](t, "POST", "/api/contacts", testToken, contactBody)
	assert.Equal(t, http.StatusCreated, status)
	assert.NotZero(t, body.Data.ID)
	assertContact(t, body.Data)
}

func TestContactCreateRequestInvalid(t *testing.T) {
	createTestUser(t)
	status, body := call[any](t, "POST", "/api/contacts", testToken, "")
	assert.Equal(t, http.StatusBadRequest, status)
	assert.NotEmpty(t, body.Errors)
}

func TestContactGetSuccess(t *testing.T) {
	createTestUser(t)
	existing := createTestContact(t)
	status, body := call[contact.Response](t, "GET", contactPath(existing.ID), testToken, "")
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, existing.ID, body.Data.ID)
	assert.Equal(t, existing.FirstName, body.Data.FirstName)
	assert.Equal(t, existing.LastName, body.Data.LastName)
	assert.Equal(t, existing.Email, body.Data.Email)
	assert.Equal(t, existing.Phone, body.Data.Phone)
}

func TestContactGetNotFound(t *testing.T) {
	createTestUser(t)
	existing := createTestContact(t)
	status, body := call[any](t, "GET", contactPath(existing.ID+1), testToken, "")
	assert.Equal(t, http.StatusNotFound, status)
	assert.NotEmpty(t, body.Errors)
}

func TestContactUpdateSuccess(t *testing.T) {
	createTestUser(t)
	existing := createTestContact(t)
	status, body := call[contact.Response](t, "PUT", contactPath(existing.ID), testToken, contactBody)
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, existing.ID, body.Data.ID)
	assertContact(t, body.Data)
}

func TestContactUpdateRequestInvalid(t *testing.T) {
	createTestUser(t)
	existing := createTestContact(t)
	status, body := call[any](t, "PUT", contactPath(existing.ID), testToken, "")
	assert.Equal(t, http.StatusBadRequest, status)
	assert.NotEmpty(t, body.Errors)
}

func TestContactUpdateNotFound(t *testing.T) {
	createTestUser(t)
	existing := createTestContact(t)
	status, body := call[any](t, "PUT", contactPath(existing.ID+1), testToken, contactBody)
	assert.Equal(t, http.StatusNotFound, status)
	assert.NotEmpty(t, body.Errors)
}

func TestContactDeleteSuccess(t *testing.T) {
	createTestUser(t)
	existing := createTestContact(t)
	status, body := call[string](t, "DELETE", contactPath(existing.ID), testToken, "")
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, "OK", body.Data)
	assert.Zero(t, count(t, &contact.Contact{}, existing.ID))
}

func TestContactDeleteNotFound(t *testing.T) {
	createTestUser(t)
	existing := createTestContact(t)
	status, body := call[any](t, "DELETE", contactPath(existing.ID+1), testToken, "")
	assert.Equal(t, http.StatusNotFound, status)
	assert.NotEmpty(t, body.Errors)
}

func TestContactSearchWithoutParameter(t *testing.T) {
	createTestUser(t)
	createManyTestContacts(t)
	status, body := call[[]contact.Response](t, "GET", "/api/contacts", testToken, "")
	assert.Equal(t, http.StatusOK, status)
	assert.Len(t, body.Data, 10)
	assert.EqualValues(t, 1, body.Paging.Page)
	assert.EqualValues(t, 2, body.Paging.TotalPage)
	assert.EqualValues(t, 15, body.Paging.TotalItem)
}

func TestContactSearchPage2(t *testing.T) {
	createTestUser(t)
	createManyTestContacts(t)
	status, body := call[[]contact.Response](t, "GET", "/api/contacts?page=2", testToken, "")
	assert.Equal(t, http.StatusOK, status)
	assert.Len(t, body.Data, 5)
	assert.EqualValues(t, 2, body.Paging.Page)
	assert.EqualValues(t, 2, body.Paging.TotalPage)
	assert.EqualValues(t, 15, body.Paging.TotalItem)
}

func TestContactSearchByName(t *testing.T) {
	createTestUser(t)
	createManyTestContacts(t)
	status, body := call[[]contact.Response](t, "GET", "/api/contacts?name=Chossy%201", testToken, "")
	assert.Equal(t, http.StatusOK, status)
	assert.Len(t, body.Data, 7)
	assert.EqualValues(t, 1, body.Paging.Page)
	assert.EqualValues(t, 1, body.Paging.TotalPage)
	assert.EqualValues(t, 7, body.Paging.TotalItem)
}

func TestContactSearchByEmail(t *testing.T) {
	createTestUser(t)
	createManyTestContacts(t)
	status, body := call[[]contact.Response](t, "GET", "/api/contacts?email=chossy1", testToken, "")
	assert.Equal(t, http.StatusOK, status)
	assert.Len(t, body.Data, 7)
	assert.EqualValues(t, 1, body.Paging.Page)
	assert.EqualValues(t, 1, body.Paging.TotalPage)
	assert.EqualValues(t, 7, body.Paging.TotalItem)
}

func TestContactSearchByPhone(t *testing.T) {
	createTestUser(t)
	createManyTestContacts(t)
	status, body := call[[]contact.Response](t, "GET", "/api/contacts?phone=12345678901", testToken, "")
	assert.Equal(t, http.StatusOK, status)
	assert.Len(t, body.Data, 7)
	assert.EqualValues(t, 1, body.Paging.Page)
	assert.EqualValues(t, 1, body.Paging.TotalPage)
	assert.EqualValues(t, 7, body.Paging.TotalItem)
}
