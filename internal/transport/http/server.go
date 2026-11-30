package http

import (
	"context"
	"net/http"

	"github.com/maksimablavatskii/ChargeHub/internal/domain"
)

type PartnerReader interface {
	ListPartners(ctx context.Context) ([]domain.Partner, error)
}

type StationReader interface {
	ListStations(ctx context.Context) ([]domain.Station, error)
	GetStationByID(ctx context.Context, id int64) (domain.Station, error)
}

type ConnectorReader interface {
	ListConnectorsByStationID(
		ctx context.Context,
		stationID int64,
	) ([]domain.Connector, error)
}

func NewHandler(
	partners PartnerReader,
	stations StationReader,
	connectors ConnectorReader,
) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /api/v1/partners", func(w http.ResponseWriter, r *http.Request) {
		partnersHandler(w, r, partners)
	})
	mux.HandleFunc("GET /api/v1/stations", func(w http.ResponseWriter, r *http.Request) {
		stationsHandler(w, r, stations)
	})
	mux.HandleFunc("GET /api/v1/stations/{id}", func(w http.ResponseWriter, r *http.Request) {
		stationByIDHandler(w, r, stations)
	})
	mux.HandleFunc("GET /api/v1/stations/{id}/connectors", func(w http.ResponseWriter, r *http.Request) {
		connectorsHandler(w, r, connectors)
	})

	return mux
}
