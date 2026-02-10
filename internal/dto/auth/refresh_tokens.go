package auth_dto

type RefreshTokensResponse struct {
	AccessToken  string `json:"access_token" validate:"required"`
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type RefreshTokensRequest struct {
	Code         string `json:"code" validate:"required"`
	RefreshToken string `json:"refresh_token" validate:"required"`
}
