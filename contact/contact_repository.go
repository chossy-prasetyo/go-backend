package contact

import (
	"context"
	"strings"

	"gorm.io/gorm"
)

type Repository interface {
	Create(ctx context.Context, contact *Contact) error
	Find(ctx context.Context, username string, id int) (Contact, error)
	Update(ctx context.Context, contact *Contact) error
	Delete(ctx context.Context, id int) error
	Search(ctx context.Context, username string, request SearchRequest) ([]Contact, int64, error)
}

type repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, contact *Contact) error {
	return r.db.WithContext(ctx).Create(contact).Error
}

func (r *repository) Find(ctx context.Context, username string, id int) (Contact, error) {

	var contact Contact
	err := r.db.WithContext(ctx).Where("id = ? AND username = ?", id, username).Take(&contact).Error
	return contact, err
}

func (r *repository) Update(ctx context.Context, contact *Contact) error {

	// Select membuat field nil disimpan sebagai NULL
	return r.db.WithContext(ctx).Model(&Contact{}).
		Where("id = ? AND username = ?", contact.ID, contact.Username).
		Select("first_name", "last_name", "email", "phone").
		Updates(contact).Error
}

func (r *repository) Delete(ctx context.Context, id int) error {

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		err := tx.Exec("DELETE FROM addresses WHERE contact_id = ?", id).Error
		if err != nil {
			return err
		}

		return tx.Delete(&Contact{}, id).Error
	})
}

func like(value string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(value)
	return "%" + escaped + "%"
}

func (r *repository) Search(ctx context.Context, username string, request SearchRequest) ([]Contact, int64, error) {

	query := r.db.WithContext(ctx).Model(&Contact{}).Where("username = ?", username)

	if request.Name != "" {
		name := like(request.Name)
		query = query.Where("(first_name LIKE ? OR last_name LIKE ?)", name, name)
	}

	if request.Email != "" {
		query = query.Where("email LIKE ?", like(request.Email))
	}

	if request.Phone != "" {
		query = query.Where("phone LIKE ?", like(request.Phone))
	}

	var total int64
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	var contacts []Contact
	err = query.Order("id ASC").
		Limit(request.Size).
		Offset((request.Page - 1) * request.Size).
		Find(&contacts).Error

	return contacts, total, err
}
