package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadReadsDotEnvAndPreservesEnvironmentOverrides(t *testing.T) {
	dir := t.TempDir()
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(originalDir); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})

	for _, key := range []string{"APP_ENV", "PORT", "DATABASE_URL", "JWT_SECRET"} {
		value, exists := os.LookupEnv(key)
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			var err error
			if exists {
				err = os.Setenv(key, value)
			} else {
				err = os.Unsetenv(key)
			}
			if err != nil {
				t.Errorf("restore %s: %v", key, err)
			}
		})
	}

	dotEnv := "APP_ENV=from-file\nPORT=9090\nDATABASE_URL=postgres://localhost/gochat\nJWT_SECRET=0123456789abcdef\n"
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(dotEnv), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APP_ENV", "from-process")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AppEnv != "from-process" {
		t.Errorf("AppEnv = %q, want process environment value", cfg.AppEnv)
	}
	if cfg.Port != "9090" {
		t.Errorf("Port = %q, want value from .env", cfg.Port)
	}
	if cfg.DatabaseURL != "postgres://localhost/gochat" {
		t.Errorf("DatabaseURL = %q, want value from .env", cfg.DatabaseURL)
	}
	if cfg.JWTSecret != "0123456789abcdef" {
		t.Errorf("JWTSecret = %q, want value from .env", cfg.JWTSecret)
	}
}
