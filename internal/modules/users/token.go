package users

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// accessClaims is what an access token says. It is signed, not encrypted:
// anyone can read it, so it holds nothing secret.
type accessClaims struct {
	Role Role `json:"role"`
	jwt.RegisteredClaims
}

func signAccessToken(user User, secret string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := accessClaims{
		Role: user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.Itoa(user.ID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}
	return signed, nil
}

// parseAccessToken checks the signature and the expiry and returns who the token is for.
func parseAccessToken(token, secret string) (userID int, role Role, err error) {
	var claims accessClaims
	_, err = jwt.ParseWithClaims(token, &claims,
		func(*jwt.Token) (any, error) { return []byte(secret), nil },
		// The algorithm is fixed here and never taken from the token itself.
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return 0, "", fmt.Errorf("parse access token: %w", err)
	}
	userID, err = strconv.Atoi(claims.Subject)
	if err != nil {
		return 0, "", fmt.Errorf("parse access token subject: %w", err)
	}
	return userID, claims.Role, nil
}

// newRefreshToken returns 32 random bytes as text. It carries no data.
func newRefreshToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate refresh token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// hashToken is what the database stores. A fast hash is enough because the token is random.
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// RefreshToken is a row of the refresh_tokens table.
type RefreshToken struct {
	ID        int
	UserID    int
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time // nil while the token is still usable
	CreatedAt time.Time
}
