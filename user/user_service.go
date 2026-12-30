package user

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"go-contact/helper"
)

type Service struct {
	repository Repository
	validate   *validator.Validate
}

func NewService(repository Repository, validate *validator.Validate) *Service {
	return &Service{repository: repository, validate: validate}
}

func hashPassword(password string) (string, error) {

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if errors.Is(err, bcrypt.ErrPasswordTooLong) {
		return "", helper.NewError(http.StatusBadRequest, "Password is too long")
	}

	return string(hash), err
}

func (s *Service) Register(ctx context.Context, request RegisterRequest) (TokenResponse, error) {

	err := s.validate.Struct(request)
	if err != nil {
		return TokenResponse{}, err
	}

	failed := helper.NewError(http.StatusBadRequest, "Registration failed")

	_, err = s.repository.FindByUsername(ctx, request.Username)
	if err == nil {
		return TokenResponse{}, failed
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return TokenResponse{}, err
	}

	hash, err := hashPassword(request.Password)
	if err != nil {
		return TokenResponse{}, err
	}

	token := uuid.NewString()

	err = s.repository.Create(ctx, &User{
		Username: request.Username,
		Password: hash,
		Name:     request.Name,
		Token:    &token,
	})

	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return TokenResponse{}, failed
	}

	if err != nil {
		return TokenResponse{}, err
	}

	return TokenResponse{Token: token}, nil
}

func (s *Service) Login(ctx context.Context, request LoginRequest) (TokenResponse, error) {

	err := s.validate.Struct(request)
	if err != nil {
		return TokenResponse{}, err
	}

	wrong := helper.NewError(http.StatusUnauthorized, "Username or password is wrong")

	user, err := s.repository.FindByUsername(ctx, request.Username)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return TokenResponse{}, wrong
	}

	if err != nil {
		return TokenResponse{}, err
	}

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.Password)) != nil {
		return TokenResponse{}, wrong
	}

	token := uuid.NewString()

	err = s.repository.Update(ctx, user.Username, map[string]any{"token": token})
	if err != nil {
		return TokenResponse{}, err
	}

	return TokenResponse{Token: token}, nil
}

func (s *Service) Update(ctx context.Context, current User, request UpdateRequest) (Response, error) {

	err := s.validate.Struct(request)
	if err != nil {
		return Response{}, err
	}

	values := map[string]any{}

	if request.Name != nil {
		values["name"] = *request.Name
		current.Name = *request.Name
	}

	if request.Password != nil {

		hash, err := hashPassword(*request.Password)
		if err != nil {
			return Response{}, err
		}

		values["password"] = hash
	}

	if len(values) > 0 {

		err := s.repository.Update(ctx, current.Username, values)
		if err != nil {
			return Response{}, err
		}
	}

	return toResponse(current), nil
}

func (s *Service) Logout(ctx context.Context, current User) error {
	return s.repository.Update(ctx, current.Username, map[string]any{"token": nil})
}
