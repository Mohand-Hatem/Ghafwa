// Command createadmin creates an admin account in the database of DATABASE_URL:
//
//	go run ./cmd/createadmin
package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/Mohand-Hatem/ghafwa/internal/modules/users"
	"github.com/Mohand-Hatem/ghafwa/internal/platform/config"
	"github.com/Mohand-Hatem/ghafwa/internal/platform/database"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config.Load()
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer func() { _ = sqlDB.Close() }()

	accounts, err := users.New(db, users.Config{
		JWTSecret:  cfg.JWTSecret,
		AccessTTL:  cfg.AccessTTL,
		RefreshTTL: cfg.RefreshTTL,
	})
	if err != nil {
		return err
	}

	// The values are typed, not passed as flags, so the password stays out of the shell history.
	// shortcut: the password shows on screen while typed; use golang.org/x/term if others can see it.
	input := bufio.NewReader(os.Stdin)
	ask := func(label string) (string, error) {
		fmt.Print(label + ": ")
		line, err := input.ReadString('\n')
		if err != nil {
			return "", fmt.Errorf("read %s: %w", strings.ToLower(label), err)
		}
		return strings.TrimRight(line, "\r\n"), nil
	}
	name, err := ask("Name")
	if err != nil {
		return err
	}
	email, err := ask("Email")
	if err != nil {
		return err
	}
	password, err := ask("Password")
	if err != nil {
		return err
	}

	admin, err := accounts.CreateAdmin(context.Background(), name, email, password)
	if err != nil {
		return err
	}
	fmt.Printf("admin created: id %d, %s\n", admin.ID, admin.Email)
	return nil
}
