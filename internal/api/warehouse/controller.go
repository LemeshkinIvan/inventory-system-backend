package warehouse_api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"warehouse_back/internal/common/helper"
	item_dto "warehouse_back/internal/dto/items"
	"warehouse_back/internal/services"

	"github.com/go-chi/chi"
)

type WarehouseController interface {
	GetItems(w http.ResponseWriter, r *http.Request)

	GetItemByBarcode(w http.ResponseWriter, r *http.Request)
	GetItemByInventary(w http.ResponseWriter, r *http.Request)

	CreateItems(w http.ResponseWriter, r *http.Request)
	CreateItem(w http.ResponseWriter, r *http.Request)

	UpdateItem(w http.ResponseWriter, r *http.Request)

	DeleteItems(w http.ResponseWriter, r *http.Request)
	DeleteItem(w http.ResponseWriter, r *http.Request)
}

type ctrlImpl struct {
	WarehouseService services.WarehouseService
}

func NewWarehouseController(s services.WarehouseService) (WarehouseController, error) {
	return &ctrlImpl{
		WarehouseService: s,
	}, nil
}

// {many}
func (ctrl *ctrlImpl) GetItems(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	data, err := ctrl.WarehouseService.GetItems(ctx)
	if err != nil {
		warehouseErrHandler(err, w)
		return
	}

	w.WriteHeader(http.StatusOK)
	helper.WriteJSON(w, data)
}

func (ctrl *ctrlImpl) CreateItems(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req item_dto.CreateItemsRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		warehouseErrHandler(err, w)
		return
	}

	if err := ctrl.WarehouseService.CreateItems(ctx, req); err != nil {
		warehouseErrHandler(err, w)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (ctrl *ctrlImpl) CreateItem(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req item_dto.ItemDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		warehouseErrHandler(err, w)
		return
	}

	if err := ctrl.WarehouseService.CreateItem(ctx, req); err != nil {
		warehouseErrHandler(err, w)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (ctrl *ctrlImpl) DeleteItems(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req item_dto.DeleteItems
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		warehouseErrHandler(err, w)
		return
	}

	if err := ctrl.WarehouseService.DeleteItems(ctx, req); err != nil {
		warehouseErrHandler(err, w)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// {id}
func (ctrl *ctrlImpl) GetItemByBarcode(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var qr = r.URL.Query().Get("qr")

	data, err := ctrl.WarehouseService.GetItemByBarcode(ctx, qr)
	if err != nil {
		warehouseErrHandler(err, w)
		return
	}

	helper.WriteJSON(w, data)
	w.WriteHeader(http.StatusOK)
}

// {qr}
func (ctrl *ctrlImpl) GetItemByInventary(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var invNum = chi.URLParam(r, "inventary")

	data, err := ctrl.WarehouseService.GetItemByInventary(ctx, invNum)
	if err != nil {
		warehouseErrHandler(err, w)
		return
	}

	helper.WriteJSON(w, data)
	w.WriteHeader(http.StatusOK)
}

func (ctrl *ctrlImpl) UpdateItem(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req item_dto.ItemDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		warehouseErrHandler(err, w)
		return
	}

	err := ctrl.WarehouseService.UpdateItem(ctx, req)
	if err != nil {
		warehouseErrHandler(err, w)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (ctrl *ctrlImpl) DeleteItem(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	fmt.Print("ebaaaaaaaaaat")
	id := chi.URLParam(r, "id")
	fmt.Println(id + "uefuefb")

	if err := ctrl.WarehouseService.DeleteItem(ctx, id); err != nil {
		warehouseErrHandler(err, w)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
