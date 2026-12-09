package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
)

// User mirrors a row of the users table owned by the existing Laravel
// application.
type User struct {
	ID              int64      `json:"id"`
	UUID            *string    `json:"uuid"`
	Username        *string    `json:"username"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	StoreName       *string    `json:"store_name"`
	StoreAddress    *string    `json:"store_address"`
	StorePhone      *string    `json:"store_phone"`
	StoreEmail      *string    `json:"store_email"`
	Photo           *string    `json:"photo"`
	Roles           *string    `json:"roles"`
	CountryID       *int64     `json:"country_id"`
	Status          *string    `json:"status"`
	CreatedAt       *time.Time `json:"created_at"`
	UpdatedAt       *time.Time `json:"updated_at"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

// Role returns the user's role normalized to lower case.
func (u User) Role() string {
	if u.Roles == nil {
		return ""
	}

	return normalizeRole(*u.Roles)
}

func normalizeRole(role string) string {
	out := make([]byte, 0, len(role))
	start := true
	for i := 0; i < len(role); i++ {
		c := role[i]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			if !start {
				out = append(out, ' ')
			}
			continue
		}
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		out = append(out, c)
		start = false
	}
	// Trim a possible trailing space.
	if n := len(out); n > 0 && out[n-1] == ' ' {
		out = out[:n-1]
	}

	return string(out)
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
