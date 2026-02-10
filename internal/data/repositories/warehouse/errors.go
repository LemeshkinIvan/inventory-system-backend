package warehouse_repo

import "errors"

var ErrUpdateItem = errors.New("cant update item")
var ErrCreateItem = errors.New("cant create item")
var ErrDeleteItems = errors.New("cant delete items")
var ErrDeleteItem = errors.New("cant delete item")

var ErrInsertItemFromArray = errors.New("failed to insert item")
var ErrNoRowsAffected = errors.New("no rows affected")
