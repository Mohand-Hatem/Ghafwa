package users

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestAccessToken(t *testing.T) {
	secret := strings.Repeat("s", 32)
	user := User{ID: 7, Role: RoleAssistant}

	good, err := signAccessToken(user, secret, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	id, role, err := parseAccessToken(good, secret)
	if err != nil || id != 7 || role != RoleAssistant {
		t.Fatalf("got id %d, role %q, error %v", id, role, err)
	}

	expired, err := signAccessToken(user, secret, -time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	otherSecret, err := signAccessToken(user, strings.Repeat("x", 32), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	claims := accessClaims{Role: RoleAdmin, RegisteredClaims: jwt.RegisteredClaims{
		Subject: "7", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
	}}
	unsigned, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}

	for name, token := range map[string]string{
		"expired":      expired,
		"wrong secret": otherSecret,
		"no signature": unsigned,
		"not a token":  "abc",
		"empty":        "",
	} {
		if _, _, err := parseAccessToken(token, secret); err == nil {
			t.Errorf("%s: the token was accepted", name)
		}
	}
}

func TestNewRejectsUnsafeSettings(t *testing.T) {
	good := Config{JWTSecret: strings.Repeat("s", 32), AccessTTL: time.Minute, RefreshTTL: time.Hour}
	if _, err := New(nil, good); err != nil {
		t.Fatalf("good settings rejected: %v", err)
	}
	short, noAccess, noRefresh := good, good, good
	short.JWTSecret, noAccess.AccessTTL, noRefresh.RefreshTTL = "short", 0, 0
	for name, config := range map[string]Config{"short secret": short, "no access ttl": noAccess, "no refresh ttl": noRefresh} {
		if _, err := New(nil, config); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
