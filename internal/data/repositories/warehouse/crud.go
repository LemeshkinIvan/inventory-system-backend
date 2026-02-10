package warehouse_repo

import (
	"context"
	"warehouse_back/internal/data/models"

	"github.com/jackc/pgx/v5"
)

func (r *impl) GetItems(ctx context.Context) ([]models.ItemModel, error) {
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
	`

	var items []models.ItemModel
	rows, err := r.Postgres.Pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item models.ItemModel
		if err := rows.Scan(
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

func (r *impl) CreateItem(ctx context.Context, data models.ItemModel) error {
	const query = `INSERT INTO items(
		name, id_types, inventary_num, qr_code,
		owner, description, id_status, 
		id_cabinet
	) VALUES($1, $2, $3, $4, $5, $6, $7, $8)`

	//fmt.Println("inventary_num:", data.InventaryNum)

	res, err := r.Postgres.Pool.Exec(
		ctx,
		query,
		data.Name,
		data.Type.Id,
		data.InventaryNum,
		data.QrCode,
		data.Owner,
		data.Description,
		data.Status.Id,
		data.Location.Id,
	)
	if err != nil {
		return err
	}

	if res.RowsAffected() == 0 {
		return ErrCreateItem
	}
	return nil
}

func (r *impl) UpdateItem(ctx context.Context, data models.ItemModel) error {
	const query = `
		UPDATE items
			SET name = $1,
				qr_code = $2,
				description = $3,
				id_status = $4,
				id_cabinet = $5,
				id_types = $6,
				owner = $7
		WHERE id = $8
	`
	cmd, err := r.Postgres.Pool.Exec(
		ctx,
		query,
		data.Name,
		data.QrCode,
		data.Description,

		data.Status.Id,
		data.Location.Id,
		data.Type.Id,
		data.Owner,

		data.Id,
	)

	if err != nil {
		return err
	}

	if cmd.RowsAffected() == 0 {
		return ErrUpdateItem
	}

	return nil
}

func (r *impl) DeleteItems(ctx context.Context, id_array []int32) error {
	const query = `
		DELETE FROM items
		WHERE id = ANY($1)
	`

	//fmt.Printf("nums: %#v\n", id_array)

	trx, err := r.Postgres.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer trx.Rollback(ctx)

	res, err := trx.Exec(ctx, query, id_array)
	if err != nil {
		return err
	}

	if res.RowsAffected() == 0 {
		return ErrDeleteItem
	}

	return trx.Commit(ctx)
}

func (r *impl) DeleteItem(ctx context.Context, id int) error {
	const query = `
		DELETE FROM items
		WHERE id = $1
	`
	cmd, err := r.Postgres.Pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if cmd.RowsAffected() == 0 {
		return ErrDeleteItem
	}

	return nil
}

func (r *impl) CreateItems(ctx context.Context, data []models.ItemModel) error {
	tx, err := r.Postgres.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	batch := &pgx.Batch{}
	query := `
		INSERT INTO items(
		name, id_types, inventary_num, qr_code,
		owner, description, id_status, id_cabinet
	) VALUES (
		$1,
		(SELECT id FROM types WHERE name = trim($2)),
		trim($3),
		$4,
		$5,
		$6,
		(SELECT id FROM statuses WHERE name = trim($7)),
		(SELECT id FROM cabinets WHERE name = trim($8))
	);
	`

	//fmt.Printf("%#v", data)

	for _, item := range data {
		batch.Queue(
			query,
			item.Name,
			item.Type.Name,
			item.InventaryNum,
			item.QrCode,
			item.Owner,
			item.Description,
			item.Status.Name,
			item.Location.Name,
		)
	}

	br := tx.SendBatch(ctx, batch)

	for i := 0; i <= len(data); i++ {
		ct, err := br.Exec()
		if err != nil {
			br.Close()
			return ErrInsertItemFromArray
		}

		if ct.RowsAffected() == 0 {
			br.Close()
			return ErrNoRowsAffected
		}
	}

	if err := br.Close(); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}
