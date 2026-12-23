package users

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// store reads and writes users in PostgreSQL.
type store struct {
	db *gorm.DB
}

func newStore(db *gorm.DB) *store {
	return &store{db: db}
}

// createUser inserts the user and fills its ID, role and timestamps.
// It returns ErrEmailTaken when the email already has an account.
func (s *store) createUser(ctx context.Context, user *User) error {
	// The database decides if the email is free, in the same statement that inserts.
	// Checking first and inserting after would let two requests both pass the check.
	result := s.db.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "email"}}, DoNothing: true}).
		Create(user)
	if result.Error != nil {
		return fmt.Errorf("insert user: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrEmailTaken
	}
	return nil
}

// findUserByEmail returns errUserNotFound when no account has this email.
func (s *store) findUserByEmail(ctx context.Context, email string) (User, error) {
	var user User
	err := s.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return User{}, errUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("find user by email: %w", err)
	}
	return user, nil
}

func (s *store) findUserByID(ctx context.Context, id int) (User, error) {
	var user User
	err := s.db.WithContext(ctx).First(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return User{}, errUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("find user by id: %w", err)
	}
	return user, nil
}

func (s *store) createRefreshToken(ctx context.Context, token *RefreshToken) error {
	if err := s.db.WithContext(ctx).Create(token).Error; err != nil {
		return fmt.Errorf("insert refresh token: %w", err)
	}
	return nil
}

// findRefreshToken returns errTokenNotFound when no token has this hash.
func (s *store) findRefreshToken(ctx context.Context, hash string) (RefreshToken, error) {
	var token RefreshToken
	err := s.db.WithContext(ctx).Where("token_hash = ?", hash).First(&token).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return RefreshToken{}, errTokenNotFound
	}
	if err != nil {
		return RefreshToken{}, fmt.Errorf("find refresh token: %w", err)
	}
	return token, nil
}

// rotateRefreshToken revokes the old token and saves the next one together.
// It returns errTokenUsed when another request revoked the old token first.
func (s *store) rotateRefreshToken(ctx context.Context, oldID int, next *RefreshToken) error {
	// One transaction: the UPDATE locks the old row until the new one is saved. A second
	// request with the same token waits, then revokes every token including the new one.
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&RefreshToken{}).
			Where("id = ? AND revoked_at IS NULL", oldID).
			Update("revoked_at", time.Now())
		if result.Error != nil {
			return fmt.Errorf("revoke refresh token: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return errTokenUsed
		}
		if err := tx.Create(next).Error; err != nil {
			return fmt.Errorf("insert refresh token: %w", err)
		}
		return nil
	})
}

// revokeRefreshToken is not an error for an unknown or already revoked token.
func (s *store) revokeRefreshToken(ctx context.Context, hash string) error {
	err := s.db.WithContext(ctx).Model(&RefreshToken{}).
		Where("token_hash = ? AND revoked_at IS NULL", hash).
		Update("revoked_at", time.Now()).Error
	if err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}
	return nil
}

func (s *store) revokeUserTokens(ctx context.Context, userID int) error {
	err := s.db.WithContext(ctx).Model(&RefreshToken{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", time.Now()).Error
	if err != nil {
		return fmt.Errorf("revoke user tokens: %w", err)
	}
	return nil
}
