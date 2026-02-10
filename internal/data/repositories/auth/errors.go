package auth_repo

import "errors"

var (
	ErrAccessTokenNotExists = errors.New("access token is not exist or was deleted")
	ErrUpdateRefreshToken   = errors.New("cant update refresh tokens")
	ErrSetAccessToCache     = errors.New("cant save at cache access token for")
)
