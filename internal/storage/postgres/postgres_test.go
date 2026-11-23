package postgres

import (
	"context"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/maksimablavatskii/ChargeHub/internal/config"
)

func TestNewPool_CanceledContext(t *testing.T) {
	cfg := config.DatabaseConfig{
		Host:     "127.0.0.1",
		Port:     5432,
		User:     "chargehub",
		Password: "test_password",
		Name:     "chargehub_test",
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	pool, err := NewPool(ctx, cfg)
	if pool != nil {
		defer pool.Close()
	}

	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	if pool != nil {
		t.Fatal("expected pool = nil, got pool != nil")
	}
}

func TestNewPool_Success(t *testing.T) {
	host := os.Getenv("DB_HOST")
	if host == "" {
		t.Skip("PostgreSQL integration test requires DB_HOST")
	}

	port, err := strconv.Atoi(os.Getenv("DB_PORT"))
	if err != nil {
		t.Fatalf("expected error strconv = nil, got: %v", err)
	}
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	name := os.Getenv("DB_NAME")

	cfg := config.DatabaseConfig{
		Host:     host,
		Port:     port,
		User:     user,
		Password: password,
		Name:     name,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := NewPool(ctx, cfg)

	if err != nil {
		t.Fatalf("expected new pool error = nil, got: %v", err)
	}

	if pool == nil {
		t.Fatal("expected pool != nil, got pool = nil")
	}

	defer pool.Close()

}
