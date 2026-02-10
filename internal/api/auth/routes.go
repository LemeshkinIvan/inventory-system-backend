package auth_api

import (
	"github.com/go-chi/chi/v5"
)

func (api *AuthApi) regRoutes() {
	api.Router.Group(func(r chi.Router) {
		r.Get("/auth/{code}", api.Controller.Login)
		r.Post("/auth/refresh", api.Controller.RefreshAccessToken)
	})
}
