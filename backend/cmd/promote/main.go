package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"exemple.com/internal/config"
	"exemple.com/internal/db"
	"exemple.com/internal/domain"
	"exemple.com/internal/user"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		slog.Error("update user admin status", "error", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	login, isAdmin, err := parseArgs(args)
	if err != nil {
		return err
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("create database pool: %w", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}

	username, err := user.NewRepository(db.New(pool)).SetAdminByLogin(ctx, login, isAdmin)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return fmt.Errorf("user %q was not found", login)
		}
		return fmt.Errorf("set admin status for %q: %w", login, err)
	}

	if isAdmin {
		fmt.Printf("User %q is now an admin.\n", username)
	} else {
		fmt.Printf("Admin privileges revoked for user %q.\n", username)
	}
	return nil
}

func parseArgs(args []string) (login string, isAdmin bool, err error) {
	isAdmin = true
	switch len(args) {
	case 1:
		login = args[0]
	case 2:
		if args[0] == "--revoke" {
			isAdmin = false
			login = args[1]
		} else if args[1] == "--revoke" {
			isAdmin = false
			login = args[0]
		} else {
			return "", false, fmt.Errorf("usage: go run ./cmd/promote [--revoke] <username-or-email>")
		}
	default:
		return "", false, fmt.Errorf("usage: go run ./cmd/promote [--revoke] <username-or-email>")
	}
	if strings.TrimSpace(login) == "" || strings.HasPrefix(login, "-") {
		return "", false, fmt.Errorf("usage: go run ./cmd/promote [--revoke] <username-or-email>")
	}
	return login, isAdmin, nil
}
