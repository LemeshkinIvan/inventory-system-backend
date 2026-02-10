package services

import (
	"context"
	"strconv"
	"warehouse_back/internal/common/helper"
	"warehouse_back/internal/data/models"
	w_r "warehouse_back/internal/data/repositories/warehouse"
	item_dto "warehouse_back/internal/dto/items"
	"warehouse_back/internal/utils"
)

type WarehouseService struct {
	WarehouseRepository w_r.WarehouseRepository
}

func NewWarehouseService(
	w_r w_r.WarehouseRepository,
) WarehouseService {
	return WarehouseService{
		WarehouseRepository: w_r,
	}
}

func (s *WarehouseService) GetItems(ctx context.Context) ([]models.ItemModel, error) {
	data, err := s.WarehouseRepository.GetItems(ctx)
	if err != nil {
		return []models.ItemModel{}, utils.RegularError{
			Err: utils.ErrServerLogic,
			Msg: err.Error(),
		}
	}

	if data == nil {
		return []models.ItemModel{}, nil
	}

	return data, nil
}

func (s *WarehouseService) UpdateItem(ctx context.Context, dto item_dto.ItemDTO) error {
	// апдейтим
	err := s.WarehouseRepository.UpdateItem(ctx, dtoToEntity(dto))
	if err != nil {
		if err.Error() == "no rows in result set" {
			return utils.RegularError{
				Err: utils.ErrBadRequest,
				Msg: "cant update",
			}
		} else {
			return utils.RegularError{
				Err: utils.ErrServerLogic,
				Msg: err.Error(),
			}
		}
	}

	return nil
}

func (s *WarehouseService) GetItemByInventary(ctx context.Context, inventary string) (*models.ItemModel, error) {
	return s.WarehouseRepository.GetItemByInventary(ctx, inventary)
}

func (s *WarehouseService) GetItemByBarcode(ctx context.Context, inventary string) (*models.ItemModel, error) {
	return s.WarehouseRepository.GetItemByBarcode(ctx, inventary)
}

func (s *WarehouseService) CreateItem(ctx context.Context, dto item_dto.ItemDTO) error {
	entity := dtoToEntity(dto)
	entity.QrCode = helper.GenQr(dto.InventaryNum)

	return s.WarehouseRepository.CreateItem(ctx, entity)
}

// file array parsing excel
func (s *WarehouseService) CreateItems(ctx context.Context, data item_dto.CreateItemsRequestDTO) error {
	items := data.Items

	var entities []models.ItemModel
	for i := 0; i < len(items); i++ {
		entities = append(entities, dtoToEntity(items[i]))
	}

	return s.WarehouseRepository.CreateItems(ctx, entities)
}

func (s *WarehouseService) DeleteItem(ctx context.Context, id string) error {
	intId, err := strconv.Atoi(id)
	if err != nil {
		return utils.RegularError{
			Err: utils.ErrServerLogic,
			Msg: err.Error(),
		}
	}
	if err := s.WarehouseRepository.DeleteItem(ctx, intId); err != nil {
		return utils.RegularError{
			Err: utils.ErrServerLogic,
			Msg: err.Error(),
		}
	}

	return nil
}

func (s *WarehouseService) DeleteItems(ctx context.Context, dto item_dto.DeleteItems) error {
	if err := s.WarehouseRepository.DeleteItems(ctx, dto.Items); err != nil {
		return utils.RegularError{
			Err: utils.ErrServerLogic,
			Msg: err.Error(),
		}
	}

	return nil
}

// жесть. мб как -то можно переделать?
func dtoToEntity(dto item_dto.ItemDTO) models.ItemModel {
	var entity models.ItemModel

	entity.Name = dto.Name
	entity.InventaryNum = dto.InventaryNum
	entity.Description = dto.Description

	entity.Location = models.InnerPairFieldObj{
		Id:   dto.Location.Id,
		Name: dto.Location.Name,
	}

	entity.Owner = dto.Owner
	entity.Status = models.InnerPairFieldObj{
		Id:   dto.Location.Id,
		Name: dto.Location.Name,
	}

	entity.Type = models.InnerPairFieldObj{
		Id:   dto.Type.Id,
		Name: dto.Type.Name,
	}

	entity.QrCode = helper.GenQr(dto.InventaryNum)
	return entity
}
