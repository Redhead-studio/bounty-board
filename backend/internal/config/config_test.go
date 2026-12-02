package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigInit(t *testing.T) {
	path := writeConfig(t, `
env: test
server:
  host: 127.0.0.1
  port: ":9090"
  timeout: 25
database:
  host: database
  port: 5433
  user: app
  password: yaml-password
  name: bounty
  sslmode: require
`)

	t.Setenv("DB_PASSWORD", "")
	t.Setenv("POSTGRES_PASSWORD", "")

	cfg, err := ConfigInit(path)
	if err != nil {
		t.Fatalf("ConfigInit() error = %v", err)
	}

	if cfg.Env != "test" {
		t.Errorf("Env = %q, want test", cfg.Env)
	}
	if cfg.Server.Host != "127.0.0.1" || cfg.Server.Port != ":9090" || cfg.Server.Timeout != 25 {
		t.Errorf("unexpected server config: %+v", cfg.Server)
	}
	if cfg.Database.Host != "database" || cfg.Database.Port != "5433" {
		t.Errorf("unexpected database host/port: %+v", cfg.Database)
	}
	if cfg.Database.User != "app" || cfg.Database.Name != "bounty" {
		t.Errorf("unexpected database config: %+v", cfg.Database)
	}
	if cfg.Database.Sslmode != "require" {
		t.Errorf("Sslmode = %q, want require", cfg.Database.Sslmode)
	}
}

func TestConfigInitEnvironmentOverrides(t *testing.T) {
	path := writeConfig(t, `
env: local
server:
  port: ":8080"
  timeout: 10
database:
  host: localhost
  port: 5432
  user: postgres
  name: app
`)

	t.Setenv("APP_ENV", "production")
	t.Setenv("SERVER_PORT", ":3000")
	t.Setenv("SERVER_TIMEOUT", "30")
	t.Setenv("DB_HOST", "postgres")
	t.Setenv("DB_PORT", "6432")
	t.Setenv("DB_PASSWORD", "secret")
	t.Setenv("DB_SSLMODE", "disable")

	cfg, err := ConfigInit(path)
	if err != nil {
		t.Fatalf("ConfigInit() error = %v", err)
	}

	if cfg.Env != "production" {
		t.Errorf("Env = %q, want production", cfg.Env)
	}
	if cfg.Server.Port != ":3000" || cfg.Server.Timeout != 30 {
		t.Errorf("unexpected server overrides: %+v", cfg.Server)
	}
	if cfg.Database.Host != "postgres" || cfg.Database.Port != "6432" {
		t.Errorf("unexpected database overrides: %+v", cfg.Database)
	}
	if cfg.Database.Password != "secret" {
		t.Errorf("Password = %q, want secret", cfg.Database.Password)
	}
	if cfg.Database.Sslmode != "disable" {
		t.Errorf("Sslmode = %q, want disable", cfg.Database.Sslmode)
	}
}

func TestConfigInitErrors(t *testing.T) {
	t.Run("missing file", func(t *testing.T) {
		if _, err := ConfigInit(filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
			t.Fatal("ConfigInit() error = nil, want file error")
		}
	})

	t.Run("invalid yaml", func(t *testing.T) {
		path := writeConfig(t, "server: [")
		if _, err := ConfigInit(path); err == nil {
			t.Fatal("ConfigInit() error = nil, want YAML error")
		}
	})
}

func writeConfig(t *testing.T, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}
