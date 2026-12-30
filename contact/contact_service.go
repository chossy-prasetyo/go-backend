package contact

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-playground/validator/v10"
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

func NotFound(err error) error {

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return helper.NewError(http.StatusNotFound, "Contact not found")
	}

	return err
}

func (s *Service) toContact(username string, request Request) (Contact, error) {

	request.LastName = helper.EmptyToNil(request.LastName)
	request.Email = helper.EmptyToNil(request.Email)
	request.Phone = helper.EmptyToNil(request.Phone)

	err := s.validate.Struct(request)
	if err != nil {
		return Contact{}, err
	}

	return Contact{
		FirstName: request.FirstName,
		LastName:  request.LastName,
		Email:     request.Email,
		Phone:     request.Phone,
		Username:  username,
	}, nil
}

func (s *Service) Create(ctx context.Context, username string, request Request) (Response, error) {

	contact, err := s.toContact(username, request)
	if err != nil {
		return Response{}, err
	}

	err = s.repository.Create(ctx, &contact)
	if err != nil {
		return Response{}, err
	}

	return toResponse(contact), nil
}

func (s *Service) Get(ctx context.Context, username string, id int) (Response, error) {

	contact, err := s.repository.Find(ctx, username, id)
	if err != nil {
		return Response{}, NotFound(err)
	}

	return toResponse(contact), nil
}

func (s *Service) Update(ctx context.Context, username string, id int, request Request) (Response, error) {

	contact, err := s.toContact(username, request)
	if err != nil {
		return Response{}, err
	}

	_, err = s.repository.Find(ctx, username, id)
	if err != nil {
		return Response{}, NotFound(err)
	}

	contact.ID = id
	err = s.repository.Update(ctx, &contact)
	if err != nil {
		return Response{}, err
	}

	return toResponse(contact), nil
}

func (s *Service) Delete(ctx context.Context, username string, id int) error {

	_, err := s.repository.Find(ctx, username, id)
	if err != nil {
		return NotFound(err)
	}

	return s.repository.Delete(ctx, id)
}

func (s *Service) Search(ctx context.Context, username string, request SearchRequest) ([]Response, helper.Paging, error) {

	err := s.validate.Struct(request)
	if err != nil {
		return nil, helper.Paging{}, err
	}

	contacts, total, err := s.repository.Search(ctx, username, request)
	if err != nil {
		return nil, helper.Paging{}, err
	}

	responses := make([]Response, 0, len(contacts)) // convert to []
	for _, contact := range contacts {
		responses = append(responses, toResponse(contact))
	}

	size := int64(request.Size)
	return responses, helper.Paging{
		Page:      request.Page,
		Size:      request.Size,
		TotalPage: (total + size - 1) / size,
		TotalItem: total,
	}, nil
}
