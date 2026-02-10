package auth_repo

import (
	"context"
	"warehouse_back/internal/storage"
)

type AuthRepository interface {
	GetUser(ctx context.Context, login string) (*string, error)
	CheckActiveTokenUserOrNot(token string) error
	UpdateRefreshToken(ctx context.Context, token string, code string) error
	CheckRefresh(ctx context.Context, refresh string) (bool, error)

	SaveAtCacheAccessToken(ctx context.Context, code string, tokens string) error
}

type impl struct {
	Postgres *storage.PostgresDB
	Cache    *storage.RistrettoCache
}

func NewAuthRepository(storage *storage.PostgresDB, c *storage.RistrettoCache) AuthRepository {
	return &impl{
		Postgres: storage,
		Cache:    c,
	}
}

func (r *impl) CheckRefresh(ctx context.Context, refresh string) (bool, error) {
	const query = `
		SELECT EXIST(
			SELECT 1
			FROM users
			WHERE refresh_token = $1'
		)
	`
	var exist bool = false

	err := r.Postgres.Pool.QueryRow(ctx, query, refresh).Scan(&exist)
	if err != nil {
		return exist, err
	}

	return exist, err
}

func (r *impl) GetUser(ctx context.Context, login string) (*string, error) {
	const query = `
		Select 
			name
		From users
		Where code = $1
	`

	var name string
	if err := r.Postgres.Pool.QueryRow(ctx, query, login).Scan(&name); err != nil {
		return nil, err
	}

	return &name, nil
}

func (r *impl) SaveAtCacheAccessToken(ctx context.Context, code string, token string) error {
	ok := r.Cache.SetAccessToken(token, code)
	if !ok {
		return ErrSetAccessToCache
	}
	return nil
}

func (r *impl) UpdateRefreshToken(ctx context.Context, token string, code string) error {
	const query = `
		UPDATE users
			SET refresh_token = $1
		WHERE code = $2
	`
	result, err := r.Postgres.Pool.Exec(ctx, query, token, code)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrUpdateRefreshToken
	}

	return nil
}

func (r *impl) CheckActiveTokenUserOrNot(token string) error {
	_, ok := r.Cache.GetString(token)
	//fmt.Printf("client code - %s \n", code)

	if !ok {
		return ErrAccessTokenNotExists
	}

	return nil
}
