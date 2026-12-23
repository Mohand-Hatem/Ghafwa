// Package users holds accounts and authentication.
package users

import "time"

// Role decides what a user is allowed to do. The database accepts only these values.
type Role string

const (
	RoleCustomer  Role = "customer"
	RoleAssistant Role = "assistant"
	RoleAdmin     Role = "admin"
)

// User is a row of the users table.
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	// PasswordHash never leaves the server.
	PasswordHash string `json:"-"`
	// The default tags let the database fill these when they are left empty.
	// Without them GORM would insert IsActive=false for every new user.
	Role      Role      `json:"role" gorm:"default:customer"`
	IsActive  bool      `json:"-" gorm:"default:true"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"-"`
}
