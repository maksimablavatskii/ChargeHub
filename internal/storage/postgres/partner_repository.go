package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/maksimablavatskii/ChargeHub/internal/domain"
)

type PartnerRepository struct {
	pool *pgxpool.Pool
}

func NewPartnerRepository(pool *pgxpool.Pool) *PartnerRepository {
	return &PartnerRepository{
		pool: pool,
	}
}

func (r *PartnerRepository) ListPartners(ctx context.Context) ([]domain.Partner, error) {
	query := `
		SELECT id, code, name, created_at
		FROM partners
		ORDER BY id
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("pool query list partners: %w", err)
	}
	defer rows.Close()

	partners := make([]domain.Partner, 0)
	for rows.Next() {
		var partner domain.Partner

		err := rows.Scan(&partner.ID, &partner.Code, &partner.Name, &partner.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("scan partner row: %w", err)
		}

		partners = append(partners, partner)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate partners rows: %w", err)
	}

	return partners, nil
}

func (r *PartnerRepository) GetPartnerByID(
	ctx context.Context,
	id int64,
) (domain.Partner, error) {
	query := `
		SELECT id, code, name, created_at
		FROM partners
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)

	var partner domain.Partner

	err := row.Scan(&partner.ID, &partner.Code, &partner.Name, &partner.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Partner{}, fmt.Errorf("partner with id %d not found: %w", id, err)
		}

		return domain.Partner{}, fmt.Errorf("scan partner row: %w", err)
	}

	return partner, nil

}
