package user

import "context"

type User struct {
	Username string `gorm:"primaryKey"`
	Password string
	Name     string
	Token    *string
}

type contextKey struct{}

func NewContext(ctx context.Context, user User) context.Context {
	return context.WithValue(ctx, contextKey{}, user)
}

// untuk route yang melewati auth middleware
func FromContext(ctx context.Context) User {
	user, _ := ctx.Value(contextKey{}).(User)
	return user
}
