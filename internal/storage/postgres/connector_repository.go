package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/maksimablavatskii/ChargeHub/internal/domain"
)

type ConnectorRepository struct {
	pool *pgxpool.Pool
}

func NewConnectorRepository(pool *pgxpool.Pool) *ConnectorRepository {
	return &ConnectorRepository{
		pool: pool,
	}
}

func (r *ConnectorRepository) ListConnectorsByStationID(
	ctx context.Context,
	stationID int64,
) ([]domain.Connector, error) {
	query := `
	SELECT id, station_id, external_id, connector_type,
       max_power_kw, created_at
	FROM connectors
	WHERE station_id = $1
	ORDER BY id
	`

	rows, err := r.pool.Query(ctx, query, stationID)
	if err != nil {
		return nil, fmt.Errorf("pool query list connector: %w", err)
	}
	defer rows.Close()

	connectors := make([]domain.Connector, 0)

	for rows.Next() {
		var connector domain.Connector

		err := rows.Scan(&connector.ID, &connector.StationID, &connector.ExternalID, &connector.ConnectorType, &connector.MaxPowerKW, &connector.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("scan connectors row: %w", err)
		}

		connectors = append(connectors, connector)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate connector rows: %w", err)
	}

	return connectors, nil
}
