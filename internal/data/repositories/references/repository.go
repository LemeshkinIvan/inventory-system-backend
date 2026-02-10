package references_repo

import (
	"context"
	"warehouse_back/internal/data/models"
	"warehouse_back/internal/storage"
)

type ReferencesRepository interface {
	GetCabinets(ctx context.Context) ([]models.InnerPairFieldObj, error)
	GetStatuses(ctx context.Context) ([]models.InnerPairFieldObj, error)
	GetTypes(ctx context.Context) ([]models.InnerPairFieldObj, error)
}

type impl struct {
	Postgres *storage.PostgresDB
	Cache    *storage.RistrettoCache
}

func NewReferencesRepository(db *storage.PostgresDB, c *storage.RistrettoCache) ReferencesRepository {
	return &impl{
		Postgres: db,
		Cache:    c,
	}
}

func (r *impl) GetCabinets(ctx context.Context) ([]models.InnerPairFieldObj, error) {
	const query = `
		Select *
		FROM cabinets
	`
	var items []models.InnerPairFieldObj
	rows, err := r.Postgres.Pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item models.InnerPairFieldObj
		if err := rows.Scan(
			&item.Id,
			&item.Name,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

func (r *impl) GetStatuses(ctx context.Context) ([]models.InnerPairFieldObj, error) {
	const query = `
		Select * 
		From statuses
	`

	var items []models.InnerPairFieldObj
	rows, err := r.Postgres.Pool.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item models.InnerPairFieldObj
		if err := rows.Scan(
			&item.Id,
			&item.Name,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

func (r *impl) GetTypes(ctx context.Context) ([]models.InnerPairFieldObj, error) {
	const query = `
		Select *
		From types
	`

	var items []models.InnerPairFieldObj
	rows, err := r.Postgres.Pool.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item models.InnerPairFieldObj
		if err := rows.Scan(
			&item.Id,
			&item.Name,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}
