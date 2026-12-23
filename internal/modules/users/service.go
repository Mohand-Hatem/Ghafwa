package users

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"
)

var (
	// ErrEmailTaken means an account with this email already exists.
	ErrEmailTaken = errors.New("email already registered")
	// ErrInvalidCredentials is the only answer to a failed login, whatever the reason.
	ErrInvalidCredentials = errors.New("invalid email or password")

	// ErrInvalidToken is the only answer to a refresh token that cannot be used.
	ErrInvalidToken = errors.New("invalid or expired refresh token")

	errUserNotFound  = errors.New("user not found")
	errTokenNotFound = errors.New("refresh token not found")
	errTokenUsed     = errors.New("refresh token already used")
)

// userStore is what the service needs from the data layer.
type userStore interface {
	createUser(ctx context.Context, user *User) error
	findUserByEmail(ctx context.Context, email string) (User, error)
	findUserByID(ctx context.Context, id int) (User, error)
	createRefreshToken(ctx context.Context, token *RefreshToken) error
	findRefreshToken(ctx context.Context, hash string) (RefreshToken, error)
	rotateRefreshToken(ctx context.Context, oldID int, next *RefreshToken) error
	revokeRefreshToken(ctx context.Context, hash string) error
	revokeUserTokens(ctx context.Context, userID int) error
}

// service holds the account rules. It knows nothing about HTTP.
type service struct {
	store  userStore
	config Config
}

func newService(store userStore, config Config) *service {
	return &service{store: store, config: config}
}

// register creates a customer account. The caller validates the input format.
// The role is never taken from the caller, so nobody can sign up as an admin.
func (s *service) register(ctx context.Context, name, email, password string) (User, error) {
	return s.create(ctx, name, email, password, RoleCustomer)
}

func (s *service) create(ctx context.Context, name, email, password string, role Role) (User, error) {
	hash, err := hashPassword(password)
	if err != nil {
		return User{}, err
	}
	user := User{Name: strings.TrimSpace(name), Email: normalizeEmail(email), PasswordHash: hash, Role: role}
	if err := s.store.createUser(ctx, &user); err != nil {
		return User{}, err
	}
	return user, nil
}

// dummyHash is compared against when the email is unknown.
var dummyHash = sync.OnceValue(func() string {
	hash, err := hashPassword("no account has this password")
	if err != nil {
		panic(err) // a fixed short password cannot fail to hash
	}
	return hash
})

// login returns the user when the email and password match an active account.
func (s *service) login(ctx context.Context, email, password string) (User, error) {
	user, err := s.store.findUserByEmail(ctx, normalizeEmail(email))
	if errors.Is(err, errUserNotFound) {
		// Spend the same time as a real check, so response times do not reveal
		// which emails have an account.
		passwordMatches(dummyHash(), password)
		return User{}, ErrInvalidCredentials
	}
	if err != nil {
		return User{}, err
	}
	if !passwordMatches(user.PasswordHash, password) || !user.IsActive {
		return User{}, ErrInvalidCredentials
	}
	return user, nil
}

// currentUser reads the account of a signed-in request. A valid token for an
// account that is gone or blocked is no longer accepted here.
func (s *service) currentUser(ctx context.Context, id int) (User, error) {
	user, err := s.store.findUserByID(ctx, id)
	if errors.Is(err, errUserNotFound) || (err == nil && !user.IsActive) {
		return User{}, ErrInvalidToken
	}
	return user, err
}

// tokenPair is what a signed-in client holds.
type tokenPair struct {
	AccessToken  string
	RefreshToken string
}

// startSession issues the first pair of tokens after register or login.
func (s *service) startSession(ctx context.Context, user User) (tokenPair, error) {
	pair, row, err := s.newTokens(user)
	if err != nil {
		return tokenPair{}, err
	}
	if err := s.store.createRefreshToken(ctx, &row); err != nil {
		return tokenPair{}, err
	}
	return pair, nil
}

// refresh trades a refresh token for a new pair. Each token works once: seeing one
// again means two parties hold it, so every session of that user ends.
func (s *service) refresh(ctx context.Context, refreshToken string) (User, tokenPair, error) {
	old, err := s.store.findRefreshToken(ctx, hashToken(refreshToken))
	if errors.Is(err, errTokenNotFound) {
		return User{}, tokenPair{}, ErrInvalidToken
	}
	if err != nil {
		return User{}, tokenPair{}, err
	}
	if old.RevokedAt != nil {
		return User{}, tokenPair{}, s.endAllSessions(ctx, old.UserID)
	}
	if time.Now().After(old.ExpiresAt) {
		return User{}, tokenPair{}, ErrInvalidToken
	}

	// Read the user again, so a new role or a blocked account takes effect here.
	user, err := s.store.findUserByID(ctx, old.UserID)
	if err != nil {
		return User{}, tokenPair{}, err
	}
	if !user.IsActive {
		return User{}, tokenPair{}, ErrInvalidToken
	}

	pair, row, err := s.newTokens(user)
	if err != nil {
		return User{}, tokenPair{}, err
	}
	err = s.store.rotateRefreshToken(ctx, old.ID, &row)
	if errors.Is(err, errTokenUsed) {
		return User{}, tokenPair{}, s.endAllSessions(ctx, old.UserID)
	}
	if err != nil {
		return User{}, tokenPair{}, err
	}
	return user, pair, nil
}

// logout ends one session. The access token stays valid until it expires.
func (s *service) logout(ctx context.Context, refreshToken string) error {
	return s.store.revokeRefreshToken(ctx, hashToken(refreshToken))
}

// endAllSessions returns ErrInvalidToken, or the store error if revoking failed.
func (s *service) endAllSessions(ctx context.Context, userID int) error {
	if err := s.store.revokeUserTokens(ctx, userID); err != nil {
		return err
	}
	return ErrInvalidToken
}

// newTokens builds a pair and the row to store for it, without saving anything.
func (s *service) newTokens(user User) (tokenPair, RefreshToken, error) {
	access, err := signAccessToken(user, s.config.JWTSecret, s.config.AccessTTL)
	if err != nil {
		return tokenPair{}, RefreshToken{}, err
	}
	refresh, err := newRefreshToken()
	if err != nil {
		return tokenPair{}, RefreshToken{}, err
	}
	row := RefreshToken{UserID: user.ID, TokenHash: hashToken(refresh), ExpiresAt: time.Now().Add(s.config.RefreshTTL)}
	return tokenPair{AccessToken: access, RefreshToken: refresh}, row, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
