package postgres

import (
	"context"
	"testing"
	"time"
)

func TestConnectorRepository_ListConnectorsByStationID(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool := setupTestPool(t, ctx)
	partnerID, _ := createTestPartner(t, ctx, pool)

	// Создаём станцию для теста.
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
		"test-station-connectors",
		"Test Station",
		"Test Street, 10",
		55.7558,
		37.6173,
	).Scan(&stationID)

	if err != nil {
		t.Fatalf("create test station: %v", err)
	}

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(), 5*time.Second,
		)
		defer cancel()

		if _, err := pool.Exec(
			cleanupCtx,
			"DELETE FROM stations WHERE id = $1",
			stationID,
		); err != nil {
			t.Errorf("cleanup station: %v", err)
		}
	})

	// Создаём два коннектора с разной мощностью.
	_, err = pool.Exec(ctx, `
		INSERT INTO connectors (
			station_id, external_id, connector_type, max_power_kw
		)
		VALUES
			($1, 'ccs2-001', 'CCS2', 150.50),
			($1, 'type2-001', 'Type 2', 22.00)
	`, stationID)

	if err != nil {
		t.Fatalf("create test connectors: %v", err)
	}

	// Коннекторы удалятся раньше станции и партнёра.
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(), 5*time.Second,
		)
		defer cancel()

		if _, err := pool.Exec(
			cleanupCtx,
			"DELETE FROM connectors WHERE station_id = $1",
			stationID,
		); err != nil {
			t.Errorf("cleanup connectors: %v", err)
		}
	})

	repo := NewConnectorRepository(pool)

	connectors, err := repo.ListConnectorsByStationID(ctx, stationID)
	if err != nil {
		t.Fatalf("ListConnectorsByStationID: %v", err)
	}

	if len(connectors) != 2 {
		t.Fatalf("expected 2 connectors, got %d", len(connectors))
	}

	first := connectors[0]
	second := connectors[1]

	if first.StationID != stationID || second.StationID != stationID {
		t.Fatal("connectors have incorrect station_id")
	}

	if first.ExternalID != "ccs2-001" ||
		first.ConnectorType != "CCS2" ||
		first.MaxPowerKW != 150.50 {
		t.Errorf("unexpected first connector: %+v", first)
	}

	if second.ExternalID != "type2-001" ||
		second.ConnectorType != "Type 2" ||
		second.MaxPowerKW != 22.00 {
		t.Errorf("unexpected second connector: %+v", second)
	}

	if first.ID == 0 || second.ID == 0 {
		t.Error("connector IDs must not be zero")
	}

	if first.CreatedAt.IsZero() || second.CreatedAt.IsZero() {
		t.Error("created_at must not be zero")
	}
}
