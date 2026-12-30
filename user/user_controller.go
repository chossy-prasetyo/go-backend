package user

import (
	"net/http"

	"github.com/julienschmidt/httprouter"

	"go-contact/helper"
)

type Controller struct{ service *Service }

func NewController(service *Service) *Controller {
	return &Controller{service: service}
}

func (c *Controller) Register(w http.ResponseWriter, r *http.Request, _ httprouter.Params) error {

	var request RegisterRequest
	err := helper.ReadJSON(w, r, &request)
	if err != nil {
		return err
	}

	result, err := c.service.Register(r.Context(), request)
	if err != nil {
		return err
	}

	return helper.WriteData(w, http.StatusCreated, result)
}

func (c *Controller) Login(w http.ResponseWriter, r *http.Request, _ httprouter.Params) error {

	var request LoginRequest
	err := helper.ReadJSON(w, r, &request)
	if err != nil {
		return err
	}

	result, err := c.service.Login(r.Context(), request)
	if err != nil {
		return err
	}

	return helper.WriteData(w, http.StatusOK, result)
}

func (c *Controller) Get(w http.ResponseWriter, r *http.Request, _ httprouter.Params) error {
	return helper.WriteData(w, http.StatusOK, toResponse(FromContext(r.Context())))
}

func (c *Controller) Update(w http.ResponseWriter, r *http.Request, _ httprouter.Params) error {

	var request UpdateRequest
	err := helper.ReadJSON(w, r, &request)
	if err != nil {
		return err
	}

	result, err := c.service.Update(r.Context(), FromContext(r.Context()), request)
	if err != nil {
		return err
	}

	return helper.WriteData(w, http.StatusOK, result)
}

func (c *Controller) Logout(w http.ResponseWriter, r *http.Request, _ httprouter.Params) error {

	err := c.service.Logout(r.Context(), FromContext(r.Context()))
	if err != nil {
		return err
	}

	return helper.WriteData(w, http.StatusOK, "OK")
}
