package warehouse_repo

import (
	"context"
	"warehouse_back/internal/data/models"
)

func (r *impl) GetItemByBarcode(ctx context.Context, qr string) (*models.ItemModel, error) {
	const query = `
		SELECT 
			i.id, 
			i.name, 
			i.qr_code, 
			i.inventary_num,
			
			t.id, 
			t.name,

			i.owner, 
			i.description,

			s.id,
			s.name,

			c.id,
			c.name
		FROM items i
		JOIN statuses s ON i.id_status = s.id
		JOIN types t ON i.id_types = t.id
		JOIN cabinets c ON i.id_cabinet = c.id
		WHERE i.qr = $1
	`

	var result models.ItemModel
	err := r.Postgres.Pool.QueryRow(
		ctx,
		query,
		qr,
	).Scan(
		&result.Id,
		&result.Name,
		&result.QrCode,
		&result.InventaryNum,

		&result.Type.Id,
		&result.Type.Name,

		&result.Owner,
		&result.Description,

		&result.Status.Id,
		&result.Status.Name,

		&result.Location.Id,
		&result.Location.Name,
	)

	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *impl) GetItemByInventary(ctx context.Context, inv string) (*models.ItemModel, error) {
	const query = `
		SELECT 
			i.id, 
			i.name, 
			i.qr_code, 
			i.inventary_num,
			
			t.id, 
			t.name,

			i.owner, 
			i.description,

			s.id,
			s.name,

			c.id,
			c.name
		FROM items i
		JOIN statuses s ON i.id_status = s.id
		JOIN types t ON i.id_types = t.id
		JOIN cabinets c ON i.id_cabinet = c.id
		Where inventary_num = $1
	`
	var item models.ItemModel
	err := r.Postgres.Pool.QueryRow(
		ctx,
		query,
		inv,
	).Scan(
		&item.Id,
		&item.Name,
		&item.QrCode,
		&item.InventaryNum,

		&item.Type.Id,
		&item.Type.Name,

		&item.Owner,
		&item.Description,

		&item.Status.Id,
		&item.Status.Name,

		&item.Location.Id,
		&item.Location.Name,
	)

	if err != nil {
		return nil, err
	}

	return &item, nil
}
