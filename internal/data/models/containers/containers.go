package containers

import (
	auth_api "warehouse_back/internal/api/auth"
	reference_api "warehouse_back/internal/api/reference"
	warehouse_api "warehouse_back/internal/api/warehouse"

	auth_repo "warehouse_back/internal/data/repositories/auth"
	references_repo "warehouse_back/internal/data/repositories/references"
	w_r "warehouse_back/internal/data/repositories/warehouse"
	"warehouse_back/internal/services"
	db "warehouse_back/internal/storage"
)

type Repositories struct {
	Auth       auth_repo.AuthRepository
	Warehouse  w_r.WarehouseRepository
	References references_repo.ReferencesRepository
}

type Srv struct {
	Auth       services.AuthServices
	Warehouse  services.WarehouseService
	References services.ReferenceService
}

type Storages struct {
	Postgres *db.PostgresDB
	Cache    *db.RistrettoCache
}

type Controllers struct {
	Auth       auth_api.AuthController
	Warehouse  warehouse_api.WarehouseController
	References reference_api.ReferencesController
}

type Apis struct {
	Auth       auth_api.AuthApi
	Warehouse  warehouse_api.WarehouseApi
	References reference_api.ReferenceApi
}
