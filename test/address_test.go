package test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"go-contact/address"
)

const addressBody = `{"street":"Jl. Padang Harapan","city":"Curup","province":"Bengkulu","country":"Indonesia","postal_code":"654321"}`

func addressesPath(contactID int) string {
	return fmt.Sprintf("/api/contacts/%d/addresses", contactID)
}

func addressPath(contactID, addressID int) string {
	return fmt.Sprintf("%s/%d", addressesPath(contactID), addressID)
}

func assertAddress(t *testing.T, data address.Response) {
	t.Helper()
	assert.Equal(t, text("Jl. Padang Harapan"), data.Street)
	assert.Equal(t, "Curup", data.City)
	assert.Equal(t, "Bengkulu", data.Province)
	assert.Equal(t, "Indonesia", data.Country)
	assert.Equal(t, text("654321"), data.PostalCode)
}

func TestAddressCreateSuccess(t *testing.T) {
	createTestUser(t)
	owner := createTestContact(t)
	status, body := call[address.Response](t, "POST", addressesPath(owner.ID), testToken, addressBody)
	assert.Equal(t, http.StatusCreated, status)
	assert.NotZero(t, body.Data.ID)
	assertAddress(t, body.Data)
}

func TestAddressCreateRequestInvalid(t *testing.T) {
	createTestUser(t)
	owner := createTestContact(t)
	status, body := call[any](t, "POST", addressesPath(owner.ID), testToken, "")
	assert.Equal(t, http.StatusBadRequest, status)
	assert.NotEmpty(t, body.Errors)
}

func TestAddressCreateContactNotFound(t *testing.T) {
	createTestUser(t)
	owner := createTestContact(t)
	status, body := call[any](t, "POST", addressesPath(owner.ID+1), testToken, addressBody)
	assert.Equal(t, http.StatusNotFound, status)
	assert.NotEmpty(t, body.Errors)
}

func TestAddressGetSuccess(t *testing.T) {
	createTestUser(t)
	owner := createTestContact(t)
	existing := createTestAddress(t, owner.ID)
	status, body := call[address.Response](t, "GET", addressPath(owner.ID, existing.ID), testToken, "")
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, existing.ID, body.Data.ID)
	assert.Equal(t, existing.Street, body.Data.Street)
	assert.Equal(t, existing.City, body.Data.City)
	assert.Equal(t, existing.Province, body.Data.Province)
	assert.Equal(t, existing.Country, body.Data.Country)
	assert.Equal(t, existing.PostalCode, body.Data.PostalCode)
}

func TestAddressGetContactNotFound(t *testing.T) {
	createTestUser(t)
	owner := createTestContact(t)
	existing := createTestAddress(t, owner.ID)
	status, body := call[any](t, "GET", addressPath(owner.ID+1, existing.ID), testToken, "")
	assert.Equal(t, http.StatusNotFound, status)
	assert.NotEmpty(t, body.Errors)
}

func TestAddressGetNotFound(t *testing.T) {
	createTestUser(t)
	owner := createTestContact(t)
	existing := createTestAddress(t, owner.ID)
	status, body := call[any](t, "GET", addressPath(owner.ID, existing.ID+1), testToken, "")
	assert.Equal(t, http.StatusNotFound, status)
	assert.NotEmpty(t, body.Errors)
}

func TestAddressUpdateSuccess(t *testing.T) {
	createTestUser(t)
	owner := createTestContact(t)
	existing := createTestAddress(t, owner.ID)
	status, body := call[address.Response](t, "PUT", addressPath(owner.ID, existing.ID), testToken, addressBody)
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, existing.ID, body.Data.ID)
	assertAddress(t, body.Data)
}

func TestAddressUpdateRequestInvalid(t *testing.T) {
	createTestUser(t)
	owner := createTestContact(t)
	existing := createTestAddress(t, owner.ID)
	status, body := call[any](t, "PUT", addressPath(owner.ID, existing.ID), testToken, "")
	assert.Equal(t, http.StatusBadRequest, status)
	assert.NotEmpty(t, body.Errors)
}

func TestAddressUpdateContactNotFound(t *testing.T) {
	createTestUser(t)
	owner := createTestContact(t)
	existing := createTestAddress(t, owner.ID)
	status, body := call[any](t, "PUT", addressPath(owner.ID+1, existing.ID), testToken, addressBody)
	assert.Equal(t, http.StatusNotFound, status)
	assert.NotEmpty(t, body.Errors)
}

func TestAddressUpdateNotFound(t *testing.T) {
	createTestUser(t)
	owner := createTestContact(t)
	existing := createTestAddress(t, owner.ID)
	status, body := call[any](t, "PUT", addressPath(owner.ID, existing.ID+1), testToken, addressBody)
	assert.Equal(t, http.StatusNotFound, status)
	assert.NotEmpty(t, body.Errors)
}

func TestAddressDeleteSuccess(t *testing.T) {
	createTestUser(t)
	owner := createTestContact(t)
	existing := createTestAddress(t, owner.ID)
	status, body := call[string](t, "DELETE", addressPath(owner.ID, existing.ID), testToken, "")
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, "OK", body.Data)
	assert.Zero(t, count(t, &address.Address{}, existing.ID))
}

func TestAddressDeleteContactNotFound(t *testing.T) {
	createTestUser(t)
	owner := createTestContact(t)
	existing := createTestAddress(t, owner.ID)
	status, body := call[any](t, "DELETE", addressPath(owner.ID+1, existing.ID), testToken, "")
	assert.Equal(t, http.StatusNotFound, status)
	assert.NotEmpty(t, body.Errors)
}

func TestAddressDeleteNotFound(t *testing.T) {
	createTestUser(t)
	owner := createTestContact(t)
	existing := createTestAddress(t, owner.ID)
	status, body := call[any](t, "DELETE", addressPath(owner.ID, existing.ID+1), testToken, "")
	assert.Equal(t, http.StatusNotFound, status)
	assert.NotEmpty(t, body.Errors)
}

func TestAddressListSuccess(t *testing.T) {
	createTestUser(t)
	owner := createTestContact(t)
	createTestAddress(t, owner.ID)
	status, body := call[[]address.Response](t, "GET", addressesPath(owner.ID), testToken, "")
	assert.Equal(t, http.StatusOK, status)
	assert.Len(t, body.Data, 1)
}

func TestAddressListContactNotFound(t *testing.T) {
	createTestUser(t)
	owner := createTestContact(t)
	status, body := call[any](t, "GET", addressesPath(owner.ID+1), testToken, "")
	assert.Equal(t, http.StatusNotFound, status)
	assert.NotEmpty(t, body.Errors)
}
