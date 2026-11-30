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

type fakePartnerReader struct {
	partners []domain.Partner
	err      error
}

func (f *fakePartnerReader) ListPartners(ctx context.Context) ([]domain.Partner, error) {
	return f.partners, f.err
}

type cancelAwarePartnerReader struct {
	started chan struct{}
}

func (f *cancelAwarePartnerReader) ListPartners(ctx context.Context) ([]domain.Partner, error) {
	close(f.started)

	<-ctx.Done()
	return nil, ctx.Err()
}

func TestGetPartners_OK(t *testing.T) {
	fake := &fakePartnerReader{
		partners: []domain.Partner{
			{ID: 1, Code: "electrogo", Name: "ElectroGo"},
		},
	}

	handler := NewHandler(fake, nil, nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/partners", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var got []domain.Partner

	err := json.NewDecoder(rec.Body).Decode(&got)
	if err != nil {
		t.Fatalf("decode responce: %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("expected one partner: got: %v", len(got))
	}

	if got[0].ID != 1 || got[0].Code != "electrogo" {
		t.Fatalf("expected id = %v, code = %v; got id = %v, code = %v", 1, "electrogo", got[0].ID, got[0].Code)
	}
}

func TestGetPartners_InternalServerError(t *testing.T) {
	fake := &fakePartnerReader{
		err: errors.New("database unavailable"),
	}

	handler := NewHandler(fake, nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/partners", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusInternalServerError,
			rec.Code,
		)
	}

	if strings.Contains(rec.Body.String(), "database unavailable") {
		t.Fatal("response exposes internal database error")
	}
}

func TestGetPartners_MarshalError(t *testing.T) {
	fake := &fakePartnerReader{
		partners: []domain.Partner{
			{
				ID:        1,
				Code:      "electrogo",
				Name:      "ElectroGo",
				CreatedAt: time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC),
			},
		},
	}

	handler := NewHandler(fake, nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/partners", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusInternalServerError,
			rec.Code,
		)
	}

	if strings.Contains(rec.Body.String(), "10000") {
		t.Fatal("response exposes internal serialization details")
	}
}

func TestGetPartners_ContextCanceled(t *testing.T) {
	fake := &cancelAwarePartnerReader{
		started: make(chan struct{}),
	}

	handler := NewHandler(fake, nil, nil)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/partners", nil)
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	done := make(chan struct{})

	go func() {
		handler.ServeHTTP(rec, req)
		close(done)
	}()

	select {
	case <-fake.started:
	case <-time.After(2 * time.Second):
		t.Fatal("repository was not called")
	}

	cancel()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("handler did not stop after context cancellation")
	}

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusInternalServerError,
			rec.Code,
		)
	}
}

func TestGetPartners_EmptyList(t *testing.T) {
	fake := &fakePartnerReader{
		partners: []domain.Partner{},
	}

	handler := NewHandler(fake, nil, nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/partners", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected Content-Type application/json, got %q", got)
	}

	if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
		t.Fatalf("expected empty JSON array [], got %q", got)
	}
}

func TestGetPartners_JSONFields(t *testing.T) {
	createdAt := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)

	fake := &fakePartnerReader{
		partners: []domain.Partner{
			{
				ID:        1,
				Code:      "electrogo",
				Name:      "ElectroGo",
				CreatedAt: createdAt,
			},
		},
	}

	handler := NewHandler(fake, nil, nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/partners", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected Content-Type application/json, got %q", got)
	}

	var got []domain.Partner
	if !strings.Contains(rec.Body.String(), `"created_at"`) {
		t.Fatal("response does not contain created_at JSON field")
	}

	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("expected 1 partner, got %d", len(got))
	}

	partner := got[0]

	if partner.ID != 1 ||
		partner.Code != "electrogo" ||
		partner.Name != "ElectroGo" ||
		!partner.CreatedAt.Equal(createdAt) {
		t.Fatalf("unexpected partner: %+v", partner)
	}
}

func TestGetPartners_DeadlineExceeded(t *testing.T) {
	fake := &cancelAwarePartnerReader{
		started: make(chan struct{}),
	}

	handler := NewHandler(fake, nil, nil)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		50*time.Millisecond,
	)
	defer cancel()

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/partners",
		nil,
	).WithContext(ctx)

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
		t.Fatalf(
			"expected context deadline exceeded, got %v",
			ctx.Err(),
		)
	}

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusInternalServerError,
			rec.Code,
		)
	}
}
