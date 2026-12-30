package middleware

import (
	"errors"
	"log"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/julienschmidt/httprouter"

	"go-contact/helper"
)

// menjalankan handler dan convert error ke response json
func Handle(next helper.HandlerFunc) httprouter.Handle {

	return func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {

		err := next(w, r, p)
		if err == nil {
			return
		}

		var responseError *helper.ResponseError
		var validationErrors validator.ValidationErrors

		switch {
		case errors.As(err, &responseError):
			helper.WriteError(w, responseError.Status, responseError.Message)

		case errors.As(err, &validationErrors):
			helper.WriteError(w, http.StatusBadRequest, validationErrors.Error())

		default:
			log.Printf("error %s %s: %v", r.Method, r.URL.Path, err)
			helper.WriteError(w, http.StatusInternalServerError, "Internal server error")
		}
	}
}
