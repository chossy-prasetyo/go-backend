package app

import (
	"net/http"
	"time"

	"gorm.io/gorm"

	"go-contact/address"
	"go-contact/contact"
	"go-contact/route"
	"go-contact/user"
)

func NewServer(config Config, db *gorm.DB) *http.Server {

	validate := NewValidator()

	userRepository := user.NewRepository(db)
	contactRepository := contact.NewRepository(db)
	addressRepository := address.NewRepository(db)

	router := route.NewRouter(
		userRepository,
		user.NewController(user.NewService(userRepository, validate)),
		contact.NewController(contact.NewService(contactRepository, validate)),
		address.NewController(address.NewService(addressRepository, contactRepository, validate)),
	)

	return &http.Server{
		Addr:              ":" + config.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}
