package http

import (
	"context"
	"net/http"

	"github.com/maksimablavatskii/ChargeHub/internal/domain"
)

type PartnerReader interface {
	ListPartners(ctx context.Context) ([]domain.Partner, error)
}

func NewHandler(partners PartnerReader) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /api/v1/partners", func(w http.ResponseWriter, r *http.Request) {
		partnersHandler(w, r, partners)
	})

	return mux
}
