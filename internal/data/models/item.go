package models

type ItemModel struct {
	Id   int64  `db:"id"`
	Name string `db:"name"`

	Type InnerPairFieldObj `db:"type"`

	InventaryNum string                  `db:"inventary_num"`
	QrCode       string                  `db:"qr_code"`
	Owner        string                  `db:"owner"`
	Description  *map[string]interface{} `db:"description"`

	Status   InnerPairFieldObj `db:"status"`
	Location InnerPairFieldObj `db:"location"`
}
