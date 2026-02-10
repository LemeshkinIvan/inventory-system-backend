package auth_api

import (
	"encoding/json"
	"net/http"
	e_h "warehouse_back/internal/common/error_handlers"
	"warehouse_back/internal/common/helper"
	auth_dto "warehouse_back/internal/dto/auth"
	"warehouse_back/internal/services"

	"github.com/go-chi/chi/v5"
)

type AuthController interface {
	Login(w http.ResponseWriter, r *http.Request)
	RefreshAccessToken(w http.ResponseWriter, r *http.Request)
}

type ctrlImpl struct {
	AuthService services.AuthServices
}

func NewAuthController(s services.AuthServices) (AuthController, error) {
	return &ctrlImpl{
		AuthService: s,
	}, nil
}

func (ctrl *ctrlImpl) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	code := chi.URLParam(r, "code")

	data, err := ctrl.AuthService.Login(ctx, code)
	if err != nil {
		authErrHandler(err, w)
		return
	}

	err = helper.WriteJSON(w, data)
	if err != nil {
		authErrHandler(e_h.ErrCantParseJson, w)
		return
	}
}

func (ctrl *ctrlImpl) RefreshAccessToken(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req auth_dto.RefreshTokensRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		authErrHandler(e_h.ErrCantParseJson, w)
		return
	}

	data, err := ctrl.AuthService.RefreshToken(ctx, req)
	if err != nil {
		authErrHandler(err, w)
		return
	}

	err = helper.WriteJSON(w, data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
