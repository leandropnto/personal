package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	Username        *string    `json:"username"`
	Role            string     `json:"role" db:",default"`
	TrainerID       *string    `json:"trainer_id"`
	StudentID       *string    `json:"student_id"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

const (
	Administrator = "administrador"
	Support       = "apoio"
	TrainerRole   = "treinador"
	StudentRole   = "estudante"
)

func Administer() auth.Ability[User] {
	return func(user *User) error { return auth.Allow(user.Role == Administrator) }
}

func BookSession() auth.Ability[User] {
	return func(user *User) error {
		return auth.Allow(user.Role == Administrator || user.Role == StudentRole && user.StudentID != nil)
	}
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
