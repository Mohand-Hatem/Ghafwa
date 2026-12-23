package users

import (
	"context"
	"errors"
	"testing"
)

// fakeStore keeps users in memory, keyed by email.
type fakeStore struct {
	userStore // the token methods are not used here

	users map[string]User
	err   error
}

func (f *fakeStore) createUser(_ context.Context, user *User) error {
	if _, taken := f.users[user.Email]; taken {
		return ErrEmailTaken
	}
	user.ID, user.IsActive = len(f.users)+1, true
	f.users[user.Email] = *user
	return nil
}

func (f *fakeStore) findUserByEmail(_ context.Context, email string) (User, error) {
	if f.err != nil {
		return User{}, f.err
	}
	user, ok := f.users[email]
	if !ok {
		return User{}, errUserNotFound
	}
	return user, nil
}

func TestRegisterAndLogin(t *testing.T) {
	ctx := context.Background()
	store := &fakeStore{users: map[string]User{}}
	svc := newService(store, Config{})

	created, err := svc.register(ctx, "  Ali  ", " Ali@Example.com ", "a good password")
	if err != nil {
		t.Fatal(err)
	}
	if created.Name != "Ali" || created.Email != "ali@example.com" {
		t.Errorf("input not cleaned: name %q, email %q", created.Name, created.Email)
	}
	if created.Role != RoleCustomer {
		t.Errorf("sign up gave the role %q", created.Role)
	}
	if created.PasswordHash == "a good password" {
		t.Error("the password was stored as plain text")
	}

	if _, err := svc.register(ctx, "Other", "ALI@example.com", "another password"); !errors.Is(err, ErrEmailTaken) {
		t.Errorf("same email in another case: got %v, want ErrEmailTaken", err)
	}

	if _, err := svc.login(ctx, "ALI@EXAMPLE.COM", "a good password"); err != nil {
		t.Errorf("right password rejected: %v", err)
	}
	for name, login := range map[string][2]string{
		"wrong password": {"ali@example.com", "not the password"},
		"unknown email":  {"nobody@example.com", "a good password"},
	} {
		if _, err := svc.login(ctx, login[0], login[1]); !errors.Is(err, ErrInvalidCredentials) {
			t.Errorf("%s: got %v, want ErrInvalidCredentials", name, err)
		}
	}

	blocked := store.users["ali@example.com"]
	blocked.IsActive = false
	store.users["ali@example.com"] = blocked
	if _, err := svc.login(ctx, "ali@example.com", "a good password"); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("inactive account: got %v, want ErrInvalidCredentials", err)
	}
}

func TestLoginKeepsStoreErrors(t *testing.T) {
	broken := errors.New("database is down")
	svc := newService(&fakeStore{err: broken}, Config{})

	// A broken database must not look like a wrong password.
	if _, err := svc.login(context.Background(), "a@example.com", "password"); !errors.Is(err, broken) {
		t.Errorf("got %v, want the store error", err)
	}
}
