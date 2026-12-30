package address

import (
	"context"

	"gorm.io/gorm"
)

type Repository interface {
	Create(ctx context.Context, address *Address) error
	Find(ctx context.Context, contactID, id int) (Address, error)
	List(ctx context.Context, contactID int) ([]Address, error)
	Update(ctx context.Context, address *Address) error
	Delete(ctx context.Context, contactID, id int) error
}

type repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, address *Address) error {
	return r.db.WithContext(ctx).Create(address).Error
}

func (r *repository) Find(ctx context.Context, contactID, id int) (Address, error) {

	var address Address
	err := r.db.WithContext(ctx).Where("id = ? AND contact_id = ?", id, contactID).Take(&address).Error
	return address, err
}

func (r *repository) List(ctx context.Context, contactID int) ([]Address, error) {

	var addresses []Address
	err := r.db.WithContext(ctx).Where("contact_id = ?", contactID).Order("id DESC").Find(&addresses).Error
	return addresses, err
}

func (r *repository) Update(ctx context.Context, address *Address) error {

	return r.db.WithContext(ctx).Model(&Address{}).
		Where("id = ? AND contact_id = ?", address.ID, address.ContactID).
		Select("street", "city", "province", "country", "postal_code").
		Updates(address).Error
}

func (r *repository) Delete(ctx context.Context, contactID, id int) error {
	return r.db.WithContext(ctx).Where("id = ? AND contact_id = ?", id, contactID).Delete(&Address{}).Error
}
