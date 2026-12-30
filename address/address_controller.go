package address

import (
	"net/http"

	"github.com/julienschmidt/httprouter"

	"go-contact/helper"
	"go-contact/user"
)

type Controller struct{ service *Service }

func NewController(service *Service) *Controller {
	return &Controller{service: service}
}

func ids(p httprouter.Params) (contactID, addressID int, err error) {

	contactID, err = helper.ParamID(p, "contactId")
	if err != nil {
		return
	}

	addressID, err = helper.ParamID(p, "addressId")
	return
}

func (c *Controller) Create(w http.ResponseWriter, r *http.Request, p httprouter.Params) error {

	contactID, err := helper.ParamID(p, "contactId")
	if err != nil {
		return err
	}

	var request Request
	err = helper.ReadJSON(w, r, &request)
	if err != nil {
		return err
	}

	result, err := c.service.Create(r.Context(), user.FromContext(r.Context()).Username, contactID, request)
	if err != nil {
		return err
	}

	return helper.WriteData(w, http.StatusCreated, result)
}

func (c *Controller) Get(w http.ResponseWriter, r *http.Request, p httprouter.Params) error {

	contactID, addressID, err := ids(p)
	if err != nil {
		return err
	}

	result, err := c.service.Get(r.Context(), user.FromContext(r.Context()).Username, contactID, addressID)
	if err != nil {
		return err
	}

	return helper.WriteData(w, http.StatusOK, result)
}

func (c *Controller) List(w http.ResponseWriter, r *http.Request, p httprouter.Params) error {

	contactID, err := helper.ParamID(p, "contactId")
	if err != nil {
		return err
	}

	result, err := c.service.List(r.Context(), user.FromContext(r.Context()).Username, contactID)
	if err != nil {
		return err
	}

	return helper.WriteData(w, http.StatusOK, result)
}

func (c *Controller) Update(w http.ResponseWriter, r *http.Request, p httprouter.Params) error {

	contactID, addressID, err := ids(p)
	if err != nil {
		return err
	}

	var request Request
	err = helper.ReadJSON(w, r, &request)
	if err != nil {
		return err
	}

	result, err := c.service.Update(r.Context(), user.FromContext(r.Context()).Username, contactID, addressID, request)
	if err != nil {
		return err
	}

	return helper.WriteData(w, http.StatusOK, result)
}

func (c *Controller) Delete(w http.ResponseWriter, r *http.Request, p httprouter.Params) error {

	contactID, addressID, err := ids(p)
	if err != nil {
		return err
	}

	err = c.service.Delete(r.Context(), user.FromContext(r.Context()).Username, contactID, addressID)
	if err != nil {
		return err
	}

	return helper.WriteData(w, http.StatusOK, "OK")
}
