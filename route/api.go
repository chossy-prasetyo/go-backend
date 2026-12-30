package route

import (
	"github.com/julienschmidt/httprouter"

	"go-contact/address"
	"go-contact/contact"
	"go-contact/helper"
	"go-contact/middleware"
	"go-contact/user"
)

func apiRoutes(
	router *httprouter.Router,
	auth func(helper.HandlerFunc) helper.HandlerFunc,
	users *user.Controller,
	contacts *contact.Controller,
	addresses *address.Controller,
) {

	private := func(handler helper.HandlerFunc) httprouter.Handle {
		return middleware.Handle(auth(handler))
	}

	router.GET("/api/users/current", private(users.Get))
	router.PATCH("/api/users/current", private(users.Update))
	router.DELETE("/api/users/logout", private(users.Logout))

	router.POST("/api/contacts", private(contacts.Create))
	router.GET("/api/contacts", private(contacts.Search))
	router.GET("/api/contacts/:contactId", private(contacts.Get))
	router.PUT("/api/contacts/:contactId", private(contacts.Update))
	router.DELETE("/api/contacts/:contactId", private(contacts.Delete))

	router.POST("/api/contacts/:contactId/addresses", private(addresses.Create))
	router.GET("/api/contacts/:contactId/addresses", private(addresses.List))
	router.GET("/api/contacts/:contactId/addresses/:addressId", private(addresses.Get))
	router.PUT("/api/contacts/:contactId/addresses/:addressId", private(addresses.Update))
	router.DELETE("/api/contacts/:contactId/addresses/:addressId", private(addresses.Delete))
}
