package models

type UserModel struct {
	Id           int64  `json:"id"`
	Name         string `json:"name"`
	RefreshToken string `json:"refresh_token"`
}
