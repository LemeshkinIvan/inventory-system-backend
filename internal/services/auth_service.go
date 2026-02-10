package services

import (
	"context"

	auth_repo "warehouse_back/internal/data/repositories/auth"
	a_d "warehouse_back/internal/dto/auth"
	"warehouse_back/internal/utils"
)

type AuthServices struct {
	AuthRepository auth_repo.AuthRepository
}

func NewAuthService(a_r auth_repo.AuthRepository) AuthServices {
	return AuthServices{
		AuthRepository: a_r,
	}
}

func (s *AuthServices) Login(ctx context.Context, code string) (*a_d.GetUserDto, error) {
	userName, err := s.AuthRepository.GetUser(ctx, code)
	if err != nil || userName == nil {
		return nil, utils.RegularError{
			Err: utils.ErrServerLogic,
			Msg: err.Error(),
		}
	}

	access, refresh, err := genTokensNewPair(code)
	if err != nil {
		return nil, utils.RegularError{
			Err: utils.ErrServerLogic,
			Msg: err.Error(),
		}
	}

	if err := s.AuthRepository.UpdateRefreshToken(ctx, *refresh, code); err != nil {
		return nil, utils.RegularError{
			Err: utils.ErrServerLogic,
			Msg: err.Error(),
		}
	}

	if err := s.AuthRepository.SaveAtCacheAccessToken(ctx, code, *access); err != nil {
		return nil, utils.RegularError{
			Err: utils.ErrServerLogic,
			Msg: err.Error(),
		}
	}

	return &a_d.GetUserDto{
		Name:         *userName,
		AccessToken:  *access,
		RefreshToken: *refresh,
	}, nil
}

func (s *AuthServices) RefreshToken(ctx context.Context, dto a_d.RefreshTokensRequest) (
	*a_d.RefreshTokensResponse, error) {
	// распарсили - вытащили код
	// создали новый код - апдейтнуои пользака и закинули ответ с токенами
	validate, err := s.AuthRepository.CheckRefresh(ctx, dto.RefreshToken)
	if err != nil {
		return nil, err
	}

	if !validate {
		return nil, utils.RegularError{
			Err: utils.ErrAuthorization,
			Msg: utils.ErrAuthorization.Error(),
		}
	}

	access, newRefresh, err := genTokensNewPair(dto.Code)
	if err != nil {
		return nil, utils.RegularError{
			Err: utils.ErrServerLogic,
			Msg: err.Error(),
		}
	}

	if err := s.AuthRepository.UpdateRefreshToken(ctx, *newRefresh, dto.Code); err != nil {
		return nil, utils.RegularError{
			Err: utils.ErrServerLogic,
			Msg: err.Error(),
		}
	}

	return &a_d.RefreshTokensResponse{
		AccessToken:  *access,
		RefreshToken: *newRefresh,
	}, nil
}

func genTokensNewPair(code string) (*string, *string, error) {
	access, err := utils.GenerateAccessToken(code)
	if err != nil {
		return nil, nil, utils.RegularError{
			Err: utils.ErrServerLogic,
			Msg: err.Error(),
		}
	}

	refresh, err := utils.GenerateRefreshToken(code)
	if err != nil {
		return nil, nil, utils.RegularError{
			Err: utils.ErrServerLogic,
			Msg: err.Error(),
		}
	}

	return &access, &refresh, nil
}
