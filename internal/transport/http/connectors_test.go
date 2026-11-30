package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/maksimablavatskii/ChargeHub/internal/domain"
)

type fakeConnectorReader struct {
	connectors         []domain.Connector
	err                error
	requestedStationID int64
}

func (f *fakeConnectorReader) ListConnectorsByStationID(
	ctx context.Context,
	stationID int64,
) ([]domain.Connector, error) {
	f.requestedStationID = stationID
	return f.connectors, f.err
}

func TestGetConnectors_OK(t *testing.T) {
	fake := &fakeConnectorReader{
		connectors: []domain.Connector{
			{
				ID:            1,
				StationID:     42,
				ExternalID:    "ccs2-001",
				ConnectorType: "CCS2",
				MaxPowerKW:    150.50,
				CreatedAt:     time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC),
			},
		},
	}

	handler := NewHandler(nil, nil, fake)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/stations/42/connectors",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected Content-Type application/json, got %q", got)
	}

	if fake.requestedStationID != 42 {
		t.Fatalf("expected station ID 42, got %d", fake.requestedStationID)
	}

	var got []domain.Connector
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("expected 1 connector, got %d", len(got))
	}

	c := got[0]

	if c.ID != 1 ||
		c.StationID != 42 ||
		c.ExternalID != "ccs2-001" ||
		c.ConnectorType != "CCS2" ||
		c.MaxPowerKW != 150.50 {
		t.Fatalf("unexpected connector: %+v", c)
	}

	if c.CreatedAt.IsZero() {
		t.Fatal("created_at must not be zero")
	}

	if !strings.Contains(rec.Body.String(), `"max_power_kw"`) {
		t.Fatal("response does not contain max_power_kw JSON field")
	}
}

func TestGetConnectors_EmptyList(t *testing.T) {
	fake := &fakeConnectorReader{
		connectors: []domain.Connector{},
	}

	handler := NewHandler(nil, nil, fake)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/stations/42/connectors",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if got := rec.Body.String(); got != "[]" {
		t.Fatalf("expected empty JSON array [], got %q", got)
	}
}

func TestGetConnectors_BadRequest(t *testing.T) {
	invalidIDs := []string{
		"abc",
		"0",
		"-1",
		"999999999999999999999",
	}

	for _, id := range invalidIDs {
		t.Run(id, func(t *testing.T) {
			fake := &fakeConnectorReader{}
			handler := NewHandler(nil, nil, fake)

			req := httptest.NewRequest(
				http.MethodGet,
				"/api/v1/stations/"+id+"/connectors",
				nil,
			)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected status 400, got %d", rec.Code)
			}
		})
	}
}

func TestGetConnectors_InternalServerError(t *testing.T) {
	fake := &fakeConnectorReader{
		err: errors.New("database unavailable"),
	}

	handler := NewHandler(nil, nil, fake)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/stations/42/connectors",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", rec.Code)
	}

	if strings.Contains(rec.Body.String(), "database unavailable") {
		t.Fatal("response exposes internal database error")
	}
}

func TestGetConnectors_MarshalError(t *testing.T) {
	fake := &fakeConnectorReader{
		connectors: []domain.Connector{
			{
				ID:        1,
				StationID: 42,
				CreatedAt: time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC),
			},
		},
	}

	handler := NewHandler(nil, nil, fake)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/stations/42/connectors",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", rec.Code)
	}

	if strings.Contains(rec.Body.String(), "year outside of range") {
		t.Fatal("response exposes internal serialization error")
	}
}
