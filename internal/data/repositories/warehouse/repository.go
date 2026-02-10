package warehouse_repo

import (
	"context"
	"warehouse_back/internal/data/models"
	db "warehouse_back/internal/storage"
)

type WarehouseRepository interface {
	GetItems(ctx context.Context) ([]models.ItemModel, error)
	GetItemByInventary(ctx context.Context, inv string) (*models.ItemModel, error)
	GetItemByBarcode(ctx context.Context, qr string) (*models.ItemModel, error)

	CreateItems(ctx context.Context, data []models.ItemModel) error
	CreateItem(ctx context.Context, data models.ItemModel) error

	UpdateItem(ctx context.Context, data models.ItemModel) error
	DeleteItems(ctx context.Context, id_array []int32) error
	DeleteItem(ctx context.Context, id int) error
}

type impl struct {
	Postgres *db.PostgresDB
	Cache    *db.RistrettoCache
}

func NewWarehouseRepository(db *db.PostgresDB, c *db.RistrettoCache) WarehouseRepository {
	return &impl{
		Postgres: db,
		Cache:    c,
	}
}
