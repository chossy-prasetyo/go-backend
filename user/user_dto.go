package user

type RegisterRequest struct {
	Username string `json:"username" validate:"required,max=100"`
	Password string `json:"password" validate:"required"`
	Name     string `json:"name" validate:"required,max=100"`
}

type LoginRequest struct {
	Username string `json:"username" validate:"required,max=100"`
	Password string `json:"password" validate:"required,max=100"`
}

type UpdateRequest struct {
	Name     *string `json:"name" validate:"omitnil,min=1,max=100"`
	Password *string `json:"password" validate:"omitnil,min=1"`
}

type TokenResponse struct {
	Token string `json:"token"`
}

type Response struct {
	Username string `json:"username"`
	Name     string `json:"name"`
}

func toResponse(user User) Response {
	return Response{
		Username: user.Username,
		Name:     user.Name,
	}
}
