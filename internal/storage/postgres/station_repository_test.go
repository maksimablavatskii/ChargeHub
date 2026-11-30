package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/maksimablavatskii/ChargeHub/internal/domain"
)

func TestStationRepository_ListStations(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool := setupTestPool(t, ctx)
	partnerID, _ := createTestPartner(t, ctx, pool)

	const externalID = "test-station-001"
	const stationName = "Test Charging Station"
	const stationAddress = "Test Street, 10"
	const latitude = 55.7558
	const longitude = 37.6173

	query := `
		INSERT INTO stations (
			partner_id, external_id, name, address,
			latitude, longitude
		)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`

	var stationID int64

	err := pool.QueryRow(
		ctx,
		query,
		partnerID,
		externalID,
		stationName,
		stationAddress,
		latitude,
		longitude,
	).Scan(&stationID)

	if err != nil {
		t.Fatalf("create test station: %v", err)
	}

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cleanupCancel()

		_, err := pool.Exec(
			cleanupCtx,
			"DELETE FROM stations WHERE id = $1",
			stationID,
		)
		if err != nil {
			t.Errorf("delete test station: %v", err)
		}
	})

	repo := NewStationRepository(pool)

	stations, err := repo.ListStations(ctx)
	if err != nil {
		t.Fatalf("ListStations: %v", err)
	}

	for _, station := range stations {
		if station.ID != stationID {
			continue
		}

		if station.PartnerID != partnerID {
			t.Errorf("expected partner_id %d, got %d",
				partnerID, station.PartnerID)
		}

		if station.ExternalID != externalID {
			t.Errorf("expected external_id %q, got %q",
				externalID, station.ExternalID)
		}

		if station.Name != stationName {
			t.Errorf("expected name %q, got %q",
				stationName, station.Name)
		}

		if station.Address != stationAddress {
			t.Errorf("expected address %q, got %q",
				stationAddress, station.Address)
		}

		if station.Latitude != latitude || station.Longitude != longitude {
			t.Errorf("unexpected coordinates: %f, %f",
				station.Latitude, station.Longitude)
		}

		if station.CreatedAt.IsZero() {
			t.Error("created_at must not be zero")
		}

		return
	}

	t.Fatalf("test station with ID %d not found", stationID)
}

func TestStationRepository_GetStationByID(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool := setupTestPool(t, ctx)
	partnerID, _ := createTestPartner(t, ctx, pool)

	var stationID int64

	err := pool.QueryRow(ctx, `
		INSERT INTO stations (
			partner_id, external_id, name, address,
			latitude, longitude
		)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`,
		partnerID,
		"station-get-by-id",
		"Test Station",
		"Test Street, 10",
		55.7558,
		37.6173,
	).Scan(&stationID)

	if err != nil {
		t.Fatalf("create test station: %v", err)
	}

	// Удаляем станцию раньше партнёра.
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cleanupCancel()

		_, err := pool.Exec(
			cleanupCtx,
			"DELETE FROM stations WHERE id = $1",
			stationID,
		)
		if err != nil {
			t.Errorf("cleanup test station: %v", err)
		}
	})

	repo := NewStationRepository(pool)

	// 1. Проверяем успешное получение станции.
	station, err := repo.GetStationByID(ctx, stationID)
	if err != nil {
		t.Fatalf("GetStationByID: %v", err)
	}

	if station.ID != stationID {
		t.Errorf("expected ID %d, got %d", stationID, station.ID)
	}

	if station.PartnerID != partnerID {
		t.Errorf("expected partner ID %d, got %d", partnerID, station.PartnerID)
	}

	if station.Name != "Test Station" {
		t.Errorf("expected Test Station, got %q", station.Name)
	}

	if station.CreatedAt.IsZero() {
		t.Error("created_at must not be zero")
	}

	// 2. Удаляем станцию и проверяем ошибку NotFound.
	_, err = pool.Exec(
		ctx,
		"DELETE FROM stations WHERE id = $1",
		stationID,
	)
	if err != nil {
		t.Fatalf("delete test station: %v", err)
	}

	_, err = repo.GetStationByID(ctx, stationID)
	if !errors.Is(err, domain.ErrStationNotFound) {
		t.Fatalf(
			"expected ErrStationNotFound, got %v",
			err,
		)
	}
}
