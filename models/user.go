package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
)

// A User is either a developer, who signs in with GitHub and sends plugins, or
// a member of the team (IsAdmin), who runs the admin panel.
type User struct {
	ID              int64            `json:"id"`
	Name            string           `json:"name"`
	Email           string           `json:"email"`
	EmailVerifiedAt *time.Time       `json:"email_verified_at"`
	Password        *string          `json:"-"`
	RememberToken   *string          `json:"-"`
	Provider        *social.Provider `json:"provider"`
	ProviderID      *string          `json:"-"`
	GitHubLogin     *string          `json:"github_login" db:"github_login"`
	Avatar          *string          `json:"avatar"`
	IsAdmin         bool             `json:"is_admin"`
	BannedAt        *time.Time       `json:"banned_at"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// Login is the user's GitHub username, or "" for someone who never used GitHub.
func (u *User) Login() string {
	if u.GitHubLogin == nil {
		return ""
	}
	return *u.GitHubLogin
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	if u.Password == nil {
		return ""
	}
	return *u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}
	return *u.RememberToken
}
