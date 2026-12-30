package user

import (
	"context"

	"gorm.io/gorm"
)

type Repository interface {
	Create(ctx context.Context, user *User) error
	FindByUsername(ctx context.Context, username string) (User, error)
	FindByToken(ctx context.Context, token string) (User, error)
	Update(ctx context.Context, username string, values map[string]any) error
}

type repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, user *User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *repository) FindByUsername(ctx context.Context, username string) (User, error) {

	var user User
	err := r.db.WithContext(ctx).Where("username = ?", username).Take(&user).Error
	return user, err
}

func (r *repository) FindByToken(ctx context.Context, token string) (User, error) {

	var user User
	err := r.db.WithContext(ctx).Where("token = ?", token).Take(&user).Error
	return user, err
}

func (r *repository) Update(ctx context.Context, username string, values map[string]any) error {
	return r.db.WithContext(ctx).Model(&User{}).Where("username = ?", username).Updates(values).Error
}
