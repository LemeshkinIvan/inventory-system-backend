package warehouse_api

import (
	"github.com/go-chi/chi/v5"
)

func (api *WarehouseApi) regRoutes() {

	api.Router.Group(func(r chi.Router) {
		r.Route("/items", func(r chi.Router) {
			r.Get("/", api.Controller.GetItems)
			r.Post("/", api.Controller.CreateItems)
			r.Put("/", api.Controller.UpdateItem)
			r.Delete("/", api.Controller.DeleteItems)

			r.Post("/single", api.Controller.CreateItem)
			r.Delete("/{id}", api.Controller.DeleteItem)

			r.Get("/inventary/{inventary}", api.Controller.GetItemByInventary)
			r.Get("/qr/{qr}", api.Controller.GetItemByBarcode)
		})
	})
}
