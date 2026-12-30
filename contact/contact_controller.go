package contact

import (
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"

	"go-contact/helper"
	"go-contact/user"
)

type Controller struct{ service *Service }

func NewController(service *Service) *Controller {
	return &Controller{service: service}
}

func (c *Controller) Create(w http.ResponseWriter, r *http.Request, _ httprouter.Params) error {

	var request Request
	err := helper.ReadJSON(w, r, &request)
	if err != nil {
		return err
	}

	result, err := c.service.Create(r.Context(), user.FromContext(r.Context()).Username, request)
	if err != nil {
		return err
	}

	return helper.WriteData(w, http.StatusCreated, result)
}

func (c *Controller) Get(w http.ResponseWriter, r *http.Request, p httprouter.Params) error {

	id, err := helper.ParamID(p, "contactId")
	if err != nil {
		return err
	}

	result, err := c.service.Get(r.Context(), user.FromContext(r.Context()).Username, id)
	if err != nil {
		return err
	}

	return helper.WriteData(w, http.StatusOK, result)
}

func (c *Controller) Update(w http.ResponseWriter, r *http.Request, p httprouter.Params) error {

	id, err := helper.ParamID(p, "contactId")
	if err != nil {
		return err
	}

	var request Request
	err = helper.ReadJSON(w, r, &request)
	if err != nil {
		return err
	}

	result, err := c.service.Update(r.Context(), user.FromContext(r.Context()).Username, id, request)
	if err != nil {
		return err
	}

	return helper.WriteData(w, http.StatusOK, result)
}

func (c *Controller) Delete(w http.ResponseWriter, r *http.Request, p httprouter.Params) error {

	id, err := helper.ParamID(p, "contactId")
	if err != nil {
		return err
	}

	err = c.service.Delete(r.Context(), user.FromContext(r.Context()).Username, id)
	if err != nil {
		return err
	}

	return helper.WriteData(w, http.StatusOK, "OK")
}

func queryInt(r *http.Request, name string, fallback int) (int, error) {

	value := r.URL.Query().Get(name)
	if value == "" {
		return fallback, nil
	}

	number, err := strconv.Atoi(value)
	if err != nil {
		return 0, helper.NewError(http.StatusBadRequest, name+" must be a number")
	}

	return number, nil
}

func (c *Controller) Search(w http.ResponseWriter, r *http.Request, _ httprouter.Params) error {

	page, err := queryInt(r, "page", 1)
	if err != nil {
		return err
	}

	size, err := queryInt(r, "size", 10)
	if err != nil {
		return err
	}

	query := r.URL.Query()
	result, paging, err := c.service.Search(r.Context(), user.FromContext(r.Context()).Username, SearchRequest{
		Name:  query.Get("name"),
		Email: query.Get("email"),
		Phone: query.Get("phone"),
		Page:  page,
		Size:  size,
	})

	if err != nil {
		return err
	}

	return helper.WriteJSON(w, http.StatusOK, helper.PageResponse{Data: result, Paging: paging})
}
