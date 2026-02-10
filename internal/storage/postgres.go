package storage

import (
	"context"
	"errors"
	"fmt"
	u "net/url"
	"warehouse_back/internal/utils"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresDB struct {
	Pool *pgxpool.Pool
}

func Connect() (*PostgresDB, error) {
	password := utils.GetString("DATABASE_PASSWORD")
	url := utils.GetString("DATABASE_ADDRESS")
	port := utils.GetInt("DATABASE_PORT")
	userName := utils.GetString("DATABASE_USER")
	nameDB := utils.GetString("DATABASE_NAME")

	encodePass := u.QueryEscape(password)
	address_str := fmt.Sprintf("%s:%d", url, port)
	login_str := fmt.Sprintf("%s:%s", userName, encodePass)
	dsn := fmt.Sprintf("postgres://%s@%s/%s", login_str, address_str, nameDB)

	//fmt.Println(dsn)

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return nil, err
	}

	if pool == nil {
		return nil, errors.New("pool is nil")
	}

	db := &PostgresDB{
		Pool: pool,
	}

	return db, nil
}

// Disconnect отписка от пула к Postgres
func (db *PostgresDB) Disconnect() {
	db.Pool.Close()
}

// ну к примеру в будущем прикольнуться
// func Insert(nameTable string, data map[string]interface{}) error {
// 	return nil
// }
