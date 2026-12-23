package users

import (
	"context"
	"errors"
	"net/mail"
	"strings"
)

// CreateAdmin creates an admin account. There is no HTTP endpoint for this on
// purpose: only someone with access to the server can run it (cmd/createadmin).
// It never changes an existing account: a taken email returns ErrEmailTaken.
func (m *Module) CreateAdmin(ctx context.Context, name, email, password string) (User, error) {
	return m.handler.service.createAdmin(ctx, name, email, password)
}

// createAdmin checks the input itself, because no request binding runs before it.
func (s *service) createAdmin(ctx context.Context, name, email, password string) (User, error) {
	email = normalizeEmail(email)
	switch address, err := mail.ParseAddress(email); {
	case strings.TrimSpace(name) == "":
		return User{}, errors.New("the name is required")
	case err != nil || address.Address != email:
		return User{}, errors.New("the email is not valid")
	case len(password) < 8:
		return User{}, errors.New("the password must be at least 8 characters")
	}
	return s.create(ctx, name, email, password, RoleAdmin)
}
