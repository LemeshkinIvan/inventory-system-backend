package reference_api

import (
	"net/http"
	e_h "warehouse_back/internal/common/error_handlers"
	"warehouse_back/internal/common/helper"
	"warehouse_back/internal/services"
)

type ReferencesController interface {
	GetStatuses(w http.ResponseWriter, r *http.Request)
	GetCabinets(w http.ResponseWriter, r *http.Request)
	GetTypes(w http.ResponseWriter, r *http.Request)
}

type ctrlImpl struct {
	ReferencesService services.ReferenceService
}

func NewReferencesController(s services.ReferenceService) (ReferencesController, error) {
	return &ctrlImpl{
		ReferencesService: s,
	}, nil
}

func (ctrl *ctrlImpl) GetStatuses(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	data, err := ctrl.ReferencesService.GetStatuses(ctx)
	if err != nil {
		referencesErrHandler(err, w)
		return
	}

	err = helper.WriteJSON(w, data)
	if err != nil {
		referencesErrHandler(e_h.ErrCantParseToJson, w)
		return
	}
}

func (ctrl *ctrlImpl) GetTypes(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	data, err := ctrl.ReferencesService.GetTypes(ctx)
	if err != nil {
		referencesErrHandler(err, w)
		return
	}

	err = helper.WriteJSON(w, data)
	if err != nil {
		referencesErrHandler(e_h.ErrCantParseToJson, w)
		return
	}
}

func (ctrl *ctrlImpl) GetCabinets(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	data, err := ctrl.ReferencesService.GetCabinets(ctx)
	if err != nil {
		referencesErrHandler(err, w)
		return
	}

	err = helper.WriteJSON(w, data)
	if err != nil {
		referencesErrHandler(e_h.ErrCantParseToJson, w)
		return
	}
}
