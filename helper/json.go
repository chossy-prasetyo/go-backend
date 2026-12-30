package helper

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
)

type HandlerFunc func(http.ResponseWriter, *http.Request, httprouter.Params) error

// menolak field tak dikenal
func ReadJSON(w http.ResponseWriter, r *http.Request, target any) error {

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()

	err := decoder.Decode(target)
	if err != nil {
		return NewError(http.StatusBadRequest, "Invalid request body: "+err.Error())
	}

	_, err = decoder.Token()
	if err != io.EOF {
		return NewError(http.StatusBadRequest, "Invalid request body")
	}

	return nil
}

func WriteJSON(w http.ResponseWriter, status int, body any) error {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
	return nil
}

func ParamID(p httprouter.Params, name string) (int, error) {

	id, err := strconv.ParseInt(p.ByName(name), 10, 32)
	if err != nil || id < 1 {
		return 0, NewError(http.StatusBadRequest, name+" must be a positive number")
	}

	return int(id), nil
}

func EmptyToNil(value *string) *string {

	if value != nil && *value == "" {
		return nil
	}

	return value
}
