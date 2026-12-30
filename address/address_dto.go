package address

// untuk create & update
type Request struct {
	Street     *string `json:"street" validate:"omitnil,max=255"`
	City       string  `json:"city" validate:"required,max=100"`
	Province   string  `json:"province" validate:"required,max=100"`
	Country    string  `json:"country" validate:"required,max=100"`
	PostalCode *string `json:"postal_code" validate:"omitnil,max=10"`
}

type Response struct {
	ID         int     `json:"id"`
	Street     *string `json:"street"`
	City       string  `json:"city"`
	Province   string  `json:"province"`
	Country    string  `json:"country"`
	PostalCode *string `json:"postal_code"`
}

func toResponse(a Address) Response {

	return Response{
		ID:         a.ID,
		Street:     a.Street,
		City:       a.City,
		Province:   a.Province,
		Country:    a.Country,
		PostalCode: a.PostalCode,
	}
}
