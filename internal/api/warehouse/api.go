package warehouse_api

import (
	"github.com/go-chi/chi/v5"
)

type WarehouseApi struct {
	Router     chi.Router
	Controller WarehouseController
}

func NewWarehouseApi(r chi.Router, s WarehouseController) *WarehouseApi {
	api := WarehouseApi{
		Router:     r,
		Controller: s,
	}

	api.regRoutes()
	return &api
}
