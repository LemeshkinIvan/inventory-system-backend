package item_dto

import (
	"warehouse_back/internal/data/models"
	common_dto "warehouse_back/internal/dto/common"
)

type CreateItemResponseDTO struct {
	Name         string                   `json:"name"`
	Type         models.InnerPairFieldObj `json:"type"`
	InventaryNum string                   `json:"inventary_num"`
	Owner        string                   `json:"owner"`

	Status   models.InnerPairFieldObj `db:"status" json:"status"`
	Location models.InnerPairFieldObj `db:"location" json:"location"`

	Qr          *string
	Description map[string]interface{} `json:"description"`
}

type CreateItemsRequestDTO struct {
	Items []ItemDTO `json:"items"`
}

type ItemDTO struct {
	Name string                  `json:"name"`
	Type common_dto.InnerPairDTO `json:"type"`

	InventaryNum string                  `json:"inventary_num"`
	Owner        string                  `json:"owner"`
	Description  *map[string]interface{} `json:"description"`

	Status   common_dto.InnerPairDTO `json:"status"`
	Location common_dto.InnerPairDTO `json:"location"`
}
