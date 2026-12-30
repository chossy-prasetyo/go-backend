package route

import (
	"log"
	"net/http"

	"github.com/julienschmidt/httprouter"

	"go-contact/address"
	"go-contact/contact"
	"go-contact/helper"
	"go-contact/middleware"
	"go-contact/user"
)

func NewRouter(
	users user.Repository,
	userController *user.Controller,
	contactController *contact.Controller,
	addressController *address.Controller,
) *httprouter.Router {

	router := httprouter.New()

	publicRoutes(router, userController)
	apiRoutes(router, middleware.Auth(users), userController, contactController, addressController)

	router.NotFound = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		helper.WriteError(w, http.StatusNotFound, "Not found")
	})

	router.MethodNotAllowed = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		helper.WriteError(w, http.StatusMethodNotAllowed, "Method not allowed")
	})

	router.PanicHandler = func(w http.ResponseWriter, r *http.Request, err interface{}) {
		log.Printf("panic %s %s: %v", r.Method, r.URL.Path, err)
		helper.WriteError(w, http.StatusInternalServerError, "Internal server error")
	}

	return router
}
