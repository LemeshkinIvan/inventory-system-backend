package services

import (
	"context"
	"warehouse_back/internal/data/models"
	references_repo "warehouse_back/internal/data/repositories/references"
)

type ReferenceService struct {
	ReferencesRepository references_repo.ReferencesRepository
}

func NewReferenceService(
	r_r references_repo.ReferencesRepository,
) ReferenceService {
	return ReferenceService{
		ReferencesRepository: r_r,
	}
}

func (s *ReferenceService) GetStatuses(ctx context.Context) ([]models.InnerPairFieldObj, error) {
	return s.ReferencesRepository.GetStatuses(ctx)
}

func (s *ReferenceService) GetTypes(ctx context.Context) ([]models.InnerPairFieldObj, error) {
	data, err := s.ReferencesRepository.GetTypes(ctx)
	if err != nil {
		return nil, err
	}

	if data == nil {
		return []models.InnerPairFieldObj{}, nil
	}

	return data, nil
}

func (s *ReferenceService) GetCabinets(ctx context.Context) ([]models.InnerPairFieldObj, error) {
	data, err := s.ReferencesRepository.GetCabinets(ctx)
	if err != nil {
		return nil, err
	}

	if data == nil {
		return []models.InnerPairFieldObj{}, nil
	}

	return data, nil
}
