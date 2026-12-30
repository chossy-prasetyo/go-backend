package helper

import "net/http"

type DataResponse struct {
	Data any `json:"data"`
}

type Paging struct {
	Page      int   `json:"page"`
	Size      int   `json:"size"`
	TotalPage int64 `json:"total_page"`
	TotalItem int64 `json:"total_item"`
}

type PageResponse struct {
	Data   any    `json:"data"`
	Paging Paging `json:"paging"`
}

type ErrorResponse struct {
	Errors string `json:"errors"`
}

func WriteData(w http.ResponseWriter, status int, data any) error {
	return WriteJSON(w, status, DataResponse{Data: data})
}

func WriteError(w http.ResponseWriter, status int, message string) {
	_ = WriteJSON(w, status, ErrorResponse{Errors: message})
}
