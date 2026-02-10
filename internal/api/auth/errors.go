package auth_api

import (
	"errors"
	"net/http"
	e_h "warehouse_back/internal/common/error_handlers"
)

func authErrHandler(e error, w http.ResponseWriter) {
	switch {
	case errors.Is(e, ErrUserNoFound):
		http.Error(w, e.Error(), http.StatusNotFound)
		return
	default:
		e_h.HttpErrHandler(e, w)
		return
	}
}

var ErrUserNoFound = errors.New("no user found")
