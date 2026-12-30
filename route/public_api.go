package route

import (
	"github.com/julienschmidt/httprouter"

	"go-contact/middleware"
	"go-contact/user"
)

func publicRoutes(router *httprouter.Router, userController *user.Controller) {

	router.POST("/api/users", middleware.Handle(userController.Register))
	router.POST("/api/users/login", middleware.Handle(userController.Login))
}
