package service

import (
	"erp-backend/internal/domain"
	"fmt"

	"github.com/google/uuid"
)

type divisionService struct {
	repo domain.DivisionRepository
}

func NweDivisionService(repo domain.DivisionRepository) domain.DivisionService {
	return &divisionService{repo: repo}
}

func (s *divisionService) GetAllDivisions(filter domain.DivisionFilter) ([]domain.Division, error) {
	divisions, err := s.repo.GetAll(filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get all divisions: %w", err)
	}
	return divisions, nil
}

func (s *divisionService) GetDivisionByID(id uuid.UUID) (*domain.Division, error) {
	division, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("division not found: %w", err)
	}
	return division, nil
}

func (s *divisionService) GetDivisionByCode(code string) (*domain.Division, error) {
	division, err := s.repo.GetByCode(code)
	if err != nil {
		return nil, fmt.Errorf("division not found: %w", err)
	}
	return division, nil
}

func (s *divisionService) CreateDivision(req *domain.CreateDivisionRequest) (*domain.Division, error) {
	//Validate: check if division code already exists
	existing, _ := s.repo.GetByCode(req.DivisionCode)
	if existing != nil {
		return nil, fmt.Errorf("division with code '%s' already exists", req.DivisionCode)
	}

	division := &domain.Division{
		DivisionCode: req.DivisionCode,
		Name:         req.Name,
		Description:  req.Description,
		IsActive:     true,
	}

	err := s.repo.Create(division)
	if err != nil {
		return nil, fmt.Errorf("failed to create division: %w", err)
	}

	return division, nil
}

func (s *divisionService) UpdateDivision(id uuid.UUID, req *domain.UpdateDivisionRequest) (*domain.Division, error) {
	// Check if division exists
	existing, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("division not found: %w", err)
	}

	division := &domain.Division{
		ID:           id,
		DivisionCode: existing.DivisionCode,
		Name:         req.Name,
		Description:  req.Description,
		IsActive:     req.IsActive,
	}

	err = s.repo.Update(division)
	if err != nil {
		return nil, fmt.Errorf("failed to update division: %w", err)
	}

	return division, nil
}

func (s *divisionService) DeleteDivision(id uuid.UUID) error {
	// Check if division exists
	_, err := s.repo.GetByID(id)
	if err != nil {
		return fmt.Errorf("division not found: %w", err)
	}

	err = s.repo.Delete(id)
	if err != nil {
		return fmt.Errorf("failed to delete division: %w", err)
	}
	return nil
}
