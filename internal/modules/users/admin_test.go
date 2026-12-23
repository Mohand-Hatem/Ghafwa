package users

import (
	"context"
	"errors"
	"testing"

	"github.com/Mohand-Hatem/ghafwa/tests/testdb"
)

func TestCreateAdmin(t *testing.T) {
	ctx := context.Background()
	svc := newService(newStore(testdb.Open(t)), Config{})

	admin, err := svc.createAdmin(ctx, "Boss", " Boss@Example.com ", "a good password")
	if err != nil {
		t.Fatal(err)
	}
	if admin.Role != RoleAdmin || !admin.IsActive || admin.Email != "boss@example.com" {
		t.Errorf("unexpected account: %+v", admin)
	}
	if _, err := svc.login(ctx, "boss@example.com", "a good password"); err != nil {
		t.Errorf("the admin cannot sign in: %v", err)
	}

	// An existing customer must not be turned into an admin.
	if _, err := svc.register(ctx, "Ali", "ali@example.com", "a good password"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.createAdmin(ctx, "Ali", "ali@example.com", "another password"); !errors.Is(err, ErrEmailTaken) {
		t.Errorf("taken email: got %v, want ErrEmailTaken", err)
	}

	for name, input := range map[string][3]string{
		"no name":        {" ", "x@example.com", "a good password"},
		"bad email":      {"X", "not-an-email", "a good password"},
		"display name":   {"X", "x <x@example.com>", "a good password"},
		"short password": {"X", "x@example.com", "short"},
	} {
		if _, err := svc.createAdmin(ctx, input[0], input[1], input[2]); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
