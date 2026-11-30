package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/maksimablavatskii/ChargeHub/internal/domain"
)

func TestGetStationByID_OK(t *testing.T) {
	fake := &fakeStationReader{
		station: domain.Station{
			ID:         42,
			PartnerID:  1,
			ExternalID: "station-42",
			Name:       "ElectroGo Station",
			Address:    "Test Street, 10",
			Latitude:   55.7558,
			Longitude:  37.6173,
		},
	}

	handler := NewHandler(nil, fake, nil)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/stations/42",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected application/json, got %q", got)
	}

	if fake.requestedID != 42 {
		t.Fatalf("expected requested ID 42, got %d", fake.requestedID)
	}

	var got domain.Station

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if got.ID != 42 ||
		got.PartnerID != 1 ||
		got.ExternalID != "station-42" ||
		got.Name != "ElectroGo Station" ||
		got.Address != "Test Street, 10" {
		t.Fatalf("unexpected station: %+v", got)
	}
}

func TestGetStationByID_BadRequest(t *testing.T) {
	invalidIDs := []string{"abc", "0", "-1"}

	for _, id := range invalidIDs {
		t.Run(id, func(t *testing.T) {
			fake := &fakeStationReader{}
			handler := NewHandler(nil, fake, nil)

			req := httptest.NewRequest(
				http.MethodGet,
				"/api/v1/stations/"+id,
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

func TestGetStationByID_NotFound(t *testing.T) {
	fake := &fakeStationReader{
		getErr: domain.ErrStationNotFound,
	}

	handler := NewHandler(nil, fake, nil)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/stations/99999",
		nil,
	)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
}

func TestGetStationByID_InternalServerError(t *testing.T) {
	fake := &fakeStationReader{
		getErr: errors.New("database unavailable"),
	}

	handler := NewHandler(nil, fake, nil)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/stations/42",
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
