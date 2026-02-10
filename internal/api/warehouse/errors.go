package warehouse_api

import (
	"errors"
	"net/http"
	"warehouse_back/internal/common/error_handlers"
)

func warehouseErrHandler(e error, w http.ResponseWriter) {
	switch {
	case errors.Is(e, ErrItemNotFound):
		http.Error(w, e.Error(), http.StatusNotFound)
		return
	default:
		error_handlers.HttpErrHandler(e, w)
		return
	}
}

var ErrItemNotFound = errors.New("item not found")
