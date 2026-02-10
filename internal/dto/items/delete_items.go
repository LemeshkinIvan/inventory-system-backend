package item_dto

type DeleteItems struct {
	Items []int32 `json:"items" validate:"required"`
}
