package auth_api

import (
	"github.com/go-chi/chi/v5"
)

type AuthApi struct {
	Router     chi.Router
	Controller AuthController
}

func NewAuthApi(r chi.Router, s AuthController) *AuthApi {
	api := AuthApi{
		Router:     r,
		Controller: s,
	}

	api.regRoutes()
	return &api
}
