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

type fakeStationReader struct {
	stations []domain.Station
	err      error

	station     domain.Station
	getErr      error
	requestedID int64
}

func (f *fakeStationReader) ListStations(ctx context.Context) ([]domain.Station, error) {
	return f.stations, f.err
}

func (f *fakeStationReader) GetStationByID(
	ctx context.Context,
	id int64,
) (domain.Station, error) {
	f.requestedID = id
	return f.station, f.getErr
}

func TestGetStations_OK(t *testing.T) {
	createdAt := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

	fake := &fakeStationReader{
		stations: []domain.Station{
			{
				ID:         1,
				PartnerID:  2,
				ExternalID: "station-001",
				Name:       "Test Station",
				Address:    "Test Street, 10",
				Latitude:   55.7558,
				Longitude:  37.6173,
				CreatedAt:  createdAt,
			},
		},
	}

	handler := NewHandler(nil, fake, nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/stations", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected application/json, got %q", got)
	}

	if !strings.Contains(rec.Body.String(), `"address"`) {
		t.Fatal("response does not contain address JSON field")
	}

	var got []domain.Station
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("expected 1 station, got %d", len(got))
	}

	s := got[0]

	if s.ID != 1 ||
		s.PartnerID != 2 ||
		s.ExternalID != "station-001" ||
		s.Name != "Test Station" ||
		s.Address != "Test Street, 10" ||
		s.Latitude != 55.7558 ||
		s.Longitude != 37.6173 ||
		!s.CreatedAt.Equal(createdAt) {
		t.Fatalf("unexpected station: %+v", s)
	}
}

func TestGetStations_EmptyList(t *testing.T) {
	fake := &fakeStationReader{
		stations: []domain.Station{},
	}

	handler := NewHandler(nil, fake, nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/stations", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected application/json, got %q", got)
	}

	if got := rec.Body.String(); got != "[]" {
		t.Fatalf("expected empty JSON array [], got %q", got)
	}
}

func TestGetStations_InternalServerError(t *testing.T) {
	fake := &fakeStationReader{
		err: errors.New("database unavailable"),
	}

	handler := NewHandler(nil, fake, nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/stations", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", rec.Code)
	}

	if strings.Contains(rec.Body.String(), "database unavailable") {
		t.Fatal("response exposes internal database error")
	}
}

func TestGetStations_MarshalError(t *testing.T) {
	fake := &fakeStationReader{
		stations: []domain.Station{
			{
				ID:        1,
				CreatedAt: time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC),
			},
		},
	}

	handler := NewHandler(nil, fake, nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/stations", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", rec.Code)
	}

	if strings.Contains(rec.Body.String(), "year outside of range") {
		t.Fatal("response exposes internal serialization error")
	}
}
