package reference_api

import (
	"errors"
	"net/http"
	"warehouse_back/internal/common/error_handlers"
)

func referencesErrHandler(e error, w http.ResponseWriter) {
	switch {
	case errors.Is(e, ErrReferenceNotFound):
		http.Error(w, e.Error(), http.StatusNotFound)
		return
	default:
		error_handlers.HttpErrHandler(e, w)
		return
	}
}

var ErrReferenceNotFound = errors.New("reference not found")
