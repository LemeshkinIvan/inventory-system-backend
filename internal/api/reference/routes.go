package reference_api

import (
	"github.com/go-chi/chi/v5"
)

func (api *ReferenceApi) regRoutes() {
	api.Router.Group(func(r chi.Router) {
		r.Get("/statuses", api.Controller.GetStatuses)
		r.Get("/types", api.Controller.GetTypes)
		r.Get("/cabs", api.Controller.GetCabinets)
	})
}
