package error_handlers

import (
	"errors"
	"net/http"
)

func HttpErrHandler(e error, w http.ResponseWriter) {
	switch {
	case errors.Is(e, ErrCantParseJson):
		http.Error(w, e.Error(), http.StatusBadRequest)
		return
	case errors.Is(e, ErrCantParseDTO):
		http.Error(w, e.Error(), http.StatusInternalServerError)
		return
	default:
		http.Error(w, e.Error(), http.StatusBadRequest)
		return
	}
}

var (
	ErrCantParseToJson = errors.New("can't parse to json")
	ErrCantParseJson   = errors.New("can't parse json")
	ErrCantParseDTO    = errors.New("can't parse dto")
)
