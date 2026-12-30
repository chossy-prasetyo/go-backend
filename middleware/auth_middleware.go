package middleware

import (
	"errors"
	"net/http"

	"github.com/julienschmidt/httprouter"
	"gorm.io/gorm"

	"go-contact/helper"
	"go-contact/user"
)

func Auth(users user.Repository) func(helper.HandlerFunc) helper.HandlerFunc {

	unauthorized := helper.NewError(http.StatusUnauthorized, "Unauthorized")

	return func(next helper.HandlerFunc) helper.HandlerFunc {

		return func(w http.ResponseWriter, r *http.Request, p httprouter.Params) error {

			token := r.Header.Get("Authorization")
			if token == "" {
				return unauthorized
			}

			current, err := users.FindByToken(r.Context(), token)
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return unauthorized
			}

			if err != nil {
				return err
			}

			return next(w, r.WithContext(user.NewContext(r.Context(), current)), p)
		}
	}
}
