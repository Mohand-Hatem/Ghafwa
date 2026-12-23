package users

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestPasswordHashing(t *testing.T) {
	const password = "correct horse battery"
	hash, err := hashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(hash, password) {
		t.Error("the hash contains the password")
	}
	if !passwordMatches(hash, password) {
		t.Error("the right password was rejected")
	}
	if passwordMatches(hash, "wrong password") {
		t.Error("a wrong password was accepted")
	}

	second, err := hashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if second == hash {
		t.Error("the same password gave the same hash twice, so there is no salt")
	}
}

func TestPasswordTooLongIsAnError(t *testing.T) {
	// 37 Arabic letters are 74 bytes: the limit counts bytes, not letters.
	_, err := hashPassword(strings.Repeat("م", 37))
	if !errors.Is(err, bcrypt.ErrPasswordTooLong) {
		t.Errorf("got %v, want bcrypt.ErrPasswordTooLong", err)
	}
}

func TestUserJSONHidesThePasswordHash(t *testing.T) {
	out, err := json.Marshal(User{Email: "a@example.com", PasswordHash: "secret-hash"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "secret-hash") {
		t.Errorf("the password hash is in the JSON: %s", out)
	}
}
