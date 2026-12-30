package address

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"

	"go-contact/contact"
	"go-contact/helper"
)

type Service struct {
	repository Repository
	contacts   contact.Repository
	validate   *validator.Validate
}

func NewService(repository Repository, contacts contact.Repository, validate *validator.Validate) *Service {
	return &Service{repository: repository, contacts: contacts, validate: validate}
}

func notFound(err error) error {

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return helper.NewError(http.StatusNotFound, "Address not found")
	}

	return err
}

// contact harus ada dan milik user yg sedang login
func (s *Service) checkContact(ctx context.Context, username string, contactID int) error {

	_, err := s.contacts.Find(ctx, username, contactID)
	return contact.NotFound(err)
}

func (s *Service) toAddress(contactID int, request Request) (Address, error) {

	request.Street = helper.EmptyToNil(request.Street)
	request.PostalCode = helper.EmptyToNil(request.PostalCode)

	err := s.validate.Struct(request)
	if err != nil {
		return Address{}, err
	}

	return Address{
		Street:     request.Street,
		City:       request.City,
		Province:   request.Province,
		Country:    request.Country,
		PostalCode: request.PostalCode,
		ContactID:  contactID,
	}, nil
}

func (s *Service) Create(ctx context.Context, username string, contactID int, request Request) (Response, error) {

	err := s.checkContact(ctx, username, contactID)
	if err != nil {
		return Response{}, err
	}

	address, err := s.toAddress(contactID, request)
	if err != nil {
		return Response{}, err
	}

	err = s.repository.Create(ctx, &address)
	if err != nil {
		return Response{}, err
	}

	return toResponse(address), nil
}

func (s *Service) Get(ctx context.Context, username string, contactID, id int) (Response, error) {

	err := s.checkContact(ctx, username, contactID)
	if err != nil {
		return Response{}, err
	}

	address, err := s.repository.Find(ctx, contactID, id)
	if err != nil {
		return Response{}, notFound(err)
	}

	return toResponse(address), nil
}

func (s *Service) List(ctx context.Context, username string, contactID int) ([]Response, error) {

	err := s.checkContact(ctx, username, contactID)
	if err != nil {
		return nil, err
	}

	addresses, err := s.repository.List(ctx, contactID)
	if err != nil {
		return nil, err
	}

	responses := make([]Response, 0, len(addresses))
	for _, address := range addresses {
		responses = append(responses, toResponse(address))
	}

	return responses, nil
}

func (s *Service) Update(ctx context.Context, username string, contactID, id int, request Request) (Response, error) {

	err := s.checkContact(ctx, username, contactID)
	if err != nil {
		return Response{}, err
	}

	address, err := s.toAddress(contactID, request)
	if err != nil {
		return Response{}, err
	}

	_, err = s.repository.Find(ctx, contactID, id)
	if err != nil {
		return Response{}, notFound(err)
	}

	address.ID = id
	err = s.repository.Update(ctx, &address)
	if err != nil {
		return Response{}, err
	}

	return toResponse(address), nil
}

func (s *Service) Delete(ctx context.Context, username string, contactID, id int) error {

	err := s.checkContact(ctx, username, contactID)
	if err != nil {
		return err
	}

	_, err = s.repository.Find(ctx, contactID, id)
	if err != nil {
		return notFound(err)
	}

	return s.repository.Delete(ctx, contactID, id)
}
