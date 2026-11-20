package config

import (
	"strings"
	"testing"
)

func TestLoad_ValidConfig(t *testing.T) {
	t.Setenv("HTTP_PORT", "8081")
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_USER", "chargehub")
	t.Setenv("DB_PASSWORD", "test_password")
	t.Setenv("DB_NAME", "chargehub_test")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.HTTPPort != 8081 {
		t.Errorf("expected HTTP port 8081, got %d",
			cfg.HTTPPort)
	}

	if cfg.DB.Host != "localhost" {
		t.Errorf("expected DB host localhost, got %s", cfg.DB.Host)
	}

	if cfg.DB.Port != 5432 {
		t.Errorf("expected DB port 5432, got %d", cfg.DB.Port)
	}

	if cfg.DB.User != "chargehub" {
		t.Errorf("expected DB user chargehub, got %s", cfg.DB.User)
	}

	if cfg.DB.Password != "test_password" {
		t.Errorf("unexpected DB password")
	}

	if cfg.DB.Name != "chargehub_test" {
		t.Errorf("expected DB name chargehub_test, got %s", cfg.DB.Name)
	}
}

func TestLoad_DefaultHTTPPort(t *testing.T) {
	t.Setenv("HTTP_PORT", "")
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_USER", "chargehub")
	t.Setenv("DB_PASSWORD", "test_password")
	t.Setenv("DB_NAME", "chargehub_test")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.HTTPPort != 8080 {
		t.Errorf("expected HTTP port 8080, got %d",
			cfg.HTTPPort)
	}
}

func TestLoad_InvalidDBPort(t *testing.T) {
	t.Setenv("HTTP_PORT", "8081")
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "abc")
	t.Setenv("DB_USER", "chargehub")
	t.Setenv("DB_PASSWORD", "test_password")
	t.Setenv("DB_NAME", "chargehub_test")

	_, err := Load()
	if err == nil {
		t.Fatal("expected an error, got nil")
	} else {
		if !strings.Contains(err.Error(), "invalid DB_PORT") {
			t.Errorf("expected DB_PORT error, got: %v", err)
		}
	}
}

func TestLoad_MissingRequiredEnv(t *testing.T) {
	envVars := []string{
		"DB_HOST",
		"DB_PORT",
		"DB_USER",
		"DB_PASSWORD",
		"DB_NAME",
	}

	for _, env := range envVars {
		t.Run(env, func(t *testing.T) {
			t.Setenv("DB_HOST", "localhost")
			t.Setenv("DB_PORT", "5432")
			t.Setenv("DB_USER", "chargehub")
			t.Setenv("DB_PASSWORD", "test_password")
			t.Setenv("DB_NAME", "chargehub_test")

			t.Setenv(env, "")

			_, err := Load()
			if err == nil {
				t.Fatalf("expected error for %s", env)
			}

			if !strings.Contains(err.Error(), env) {
				t.Errorf("expected error for %s, got %v", env, err)
			}
		})
	}
}
