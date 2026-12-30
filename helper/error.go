package helper

type ResponseError struct {
	Status  int
	Message string
}

func (e *ResponseError) Error() string {
	return e.Message
}

func NewError(status int, message string) error {
	return &ResponseError{Status: status, Message: message}
}
