package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/maksimablavatskii/ChargeHub/internal/domain"
)

type StationRepository struct {
	pool *pgxpool.Pool
}

func NewStationRepository(pool *pgxpool.Pool) *StationRepository {
	return &StationRepository{
		pool: pool,
	}
}

func (r *StationRepository) ListStations(ctx context.Context) ([]domain.Station, error) {
	query := `
	SELECT id, partner_id, external_id, name, address,
       latitude, longitude, created_at
	FROM stations
	ORDER BY id
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("pool query list stations: %w", err)
	}
	defer rows.Close()

	stations := make([]domain.Station, 0)
	for rows.Next() {
		var station domain.Station

		err := rows.Scan(&station.ID, &station.PartnerID, &station.ExternalID, &station.Name, &station.Address, &station.Latitude, &station.Longitude, &station.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("scan station row: %w", err)
		}

		stations = append(stations, station)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate station rows: %w", err)
	}

	return stations, nil
}

func (r *StationRepository) GetStationByID(
	ctx context.Context,
	id int64,
) (domain.Station, error) {
	query := `
	SELECT id, partner_id, external_id, name, address,
       latitude, longitude, created_at
	FROM stations
	WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)

	var station domain.Station

	err := row.Scan(&station.ID, &station.PartnerID, &station.ExternalID, &station.Name, &station.Address, &station.Latitude, &station.Longitude, &station.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Station{}, fmt.Errorf(
				"station with id %d: %w",
				id,
				domain.ErrStationNotFound,
			)
		}

		return domain.Station{}, fmt.Errorf("scan station row: %w", err)
	}

	return station, nil
}
