package reference_api

import (
	"github.com/go-chi/chi/v5"
)

type ReferenceApi struct {
	Router     chi.Router
	Controller ReferencesController
}

func NewReferenceApi(r chi.Router, c ReferencesController) *ReferenceApi {
	api := ReferenceApi{
		Router:     r,
		Controller: c,
	}

	api.regRoutes()
	return &api
}
