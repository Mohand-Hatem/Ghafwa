package users

import (
	"context"
	"errors"
	"testing"

	"github.com/Mohand-Hatem/ghafwa/tests/testdb"
)

func TestStore(t *testing.T) {
	ctx := context.Background()
	store := newStore(testdb.Open(t))

	user := User{Name: "Ali", Email: "ali@example.com", PasswordHash: "hash"}
	if err := store.createUser(ctx, &user); err != nil {
		t.Fatal(err)
	}
	if user.ID == 0 || user.Role != RoleCustomer || !user.IsActive {
		t.Errorf("defaults not filled: id %d, role %q, active %v", user.ID, user.Role, user.IsActive)
	}

	second := User{Name: "Other", Email: "ali@example.com", PasswordHash: "hash"}
	if err := store.createUser(ctx, &second); !errors.Is(err, ErrEmailTaken) {
		t.Errorf("duplicate email: got %v, want ErrEmailTaken", err)
	}

	found, err := store.findUserByEmail(ctx, "ali@example.com")
	if err != nil {
		t.Fatal(err)
	}
	// What was read back must match what is in the database, not only what Go set.
	if found.ID != user.ID || found.Name != "Ali" || found.Role != RoleCustomer || !found.IsActive {
		t.Errorf("unexpected user: %+v", found)
	}

	if _, err := store.findUserByEmail(ctx, "nobody@example.com"); !errors.Is(err, errUserNotFound) {
		t.Errorf("unknown email: got %v, want errUserNotFound", err)
	}
}
