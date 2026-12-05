package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

// User is the single operator account type. Laravel's auth reads the ID,
// Password (the bcrypt hash), and RememberToken fields by name, and finds
// users by Username because bootstrap registers auth.Session with
// Username: "username".
type User struct {
	ID            int64      `json:"id"`
	Username      string     `json:"username"`
	Password      string     `json:"-"`
	RememberToken *string    `json:"-"`
	LastLoginAt   *time.Time `json:"last_login_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func CurrentUsername(ctx context.Context) string {
	if user := CurrentUser(ctx); user != nil {
		return user.Username
	}

	return ""
}
