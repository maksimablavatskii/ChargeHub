package postgres

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/maksimablavatskii/ChargeHub/internal/config"
)

func setupTestPool(t *testing.T, ctx context.Context) *pgxpool.Pool {
	t.Helper()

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

	pool, err := NewPool(ctx, cfg)
	if err != nil {
		t.Fatalf("create newpool: %v", err)
	}
	t.Cleanup(pool.Close)

	return pool
}

func createTestPartner(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
) (int64, string) {
	t.Helper()

	query := `
		INSERT INTO partners(code, name)
		VALUES($1, $2)
		RETURNING id
	`

	var partnerID int64

	testCode := fmt.Sprintf("test_partner_%d", time.Now().UnixNano())

	row := pool.QueryRow(ctx, query, testCode, "Test Partner")
	err := row.Scan(&partnerID)
	if err != nil {
		t.Fatalf("row scan: %v", err)
	}

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cleanupCancel()

		_, err := pool.Exec(
			cleanupCtx,
			"DELETE FROM partners WHERE id = $1",
			partnerID,
		)
		if err != nil {
			t.Errorf("cleanup test partner: %v", err)
		}
	})

	return partnerID, testCode
}

func TestPartnerRepository_ListPartners(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool := setupTestPool(t, ctx)

	repo := NewPartnerRepository(pool)

	partnerID, partnerCode := createTestPartner(t, ctx, pool)

	partners, err := repo.ListPartners(ctx)
	if err != nil {
		t.Fatalf("list partners: %v", err)
	}

	if len(partners) == 0 {
		t.Fatal("expected at least one partner, got none")
	}

	for _, partner := range partners {
		if partner.ID == partnerID && partner.Code == partnerCode {
			return
		}
	}

	t.Fatalf("partner id = %v, not found", partnerID)

}

func TestPartnerRepository_GetPartnerByID(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool := setupTestPool(t, ctx)

	repo := NewPartnerRepository(pool)

	partnerID, partnerCode := createTestPartner(t, ctx, pool)

	partner, err := repo.GetPartnerByID(ctx, partnerID)
	if err != nil {
		t.Fatalf("get partner id: %v", err)
	}

	if partner.ID != partnerID {
		t.Errorf("expected partner id = %v, got id = %v", partnerID, partner.ID)
	}

	if partner.Code != partnerCode {
		t.Errorf("expected code %q, got %q", partnerCode, partner.Code)
	}

	missingID := int64(-1)

	_, err = repo.GetPartnerByID(ctx, missingID)
	if err == nil {
		t.Fatalf("expected err != nil, got err = nil")
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("expected err = %v, got err: %v", pgx.ErrNoRows, err)
	}

}
