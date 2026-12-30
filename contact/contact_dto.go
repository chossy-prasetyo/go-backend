package contact

// untuk create & update
type Request struct {
	FirstName string  `json:"first_name" validate:"required,max=100"`
	LastName  *string `json:"last_name" validate:"omitnil,max=100"`
	Email     *string `json:"email" validate:"omitnil,max=200,email"`
	Phone     *string `json:"phone" validate:"omitnil,max=20"`
}

type SearchRequest struct {
	Name  string
	Email string
	Phone string
	Page  int `json:"page" validate:"min=1,max=1000000"`
	Size  int `json:"size" validate:"min=1,max=100"`
}

type Response struct {
	ID        int     `json:"id"`
	FirstName string  `json:"first_name"`
	LastName  *string `json:"last_name"`
	Email     *string `json:"email"`
	Phone     *string `json:"phone"`
}

func toResponse(c Contact) Response {
	return Response{
		ID:        c.ID,
		FirstName: c.FirstName,
		LastName:  c.LastName,
		Email:     c.Email,
		Phone:     c.Phone,
	}
}
