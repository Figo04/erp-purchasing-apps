package service

import (
	"erp-backend/internal/domain"
	"fmt"

	"github.com/google/uuid"
)

type categoryService struct {
	repo domain.CategoryRepository
}

func NewCategoryService(repo domain.CategoryRepository) domain.CategoryService {
	return &categoryService{repo: repo}
}

func (s *categoryService) GetAllCategories(filter domain.CategoryFilter) ([]domain.Category, error) {
	categories, err := s.repo.GetAll(filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get all categories: %w", err)
	}
	return categories, nil
}

func (s *categoryService) GetCategoryByID(id uuid.UUID) (*domain.Category, error) {
	category, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("category not found: %w", err)
	}
	return category, nil
}

func (s *categoryService) GetCategoryByCode(code string) (*domain.Category, error) {
	category, err := s.repo.GetByCode(code)
	if err != nil {
		return nil, fmt.Errorf("category not found: %w", err)
	}
	return category, nil
}

func (s *categoryService) GetCategoryTree() ([]domain.Category, error) {
	// Get main categories 
	mainCategories, err := s.repo.GetMainCategoires()
	if err != nil {
		return nil, fmt.Errorf("failed to get main categories: %w", err)
	}

	// For each main category, get its children
	for i := range mainCategories {
		children, err := s.repo.GetSubCategories(mainCategories[i].ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get sub categories: %w", err)
		}
		mainCategories[i].Children = children
	}

	return mainCategories, nil
}

func (s *categoryService) CreateCategory(req *domain.CreateCategoryRequest) (*domain.Category, error) {
	// Validate: check if code already exists
	existing, _ := s.repo.GetByCode(req.Code)
	if existing != nil {
		return nil, fmt.Errorf("category with code '%s' already exists", req.Code)
	}

	// Validate: if parent_id provided, check if parent exists
	if req.ParentID != nil {
		_, err := s.repo.GetByID(*req.ParentID)
		if err != nil {
			return nil, fmt.Errorf("parent category not found")
		}
	}

	category := &domain.Category{
		ParentID:    req.ParentID,
		Code:        req.Code,
		Name:        req.Name,
		Description: req.Description,
		IsActive:    true,
	}

	err := s.repo.Create(category)
	if err != nil {
		return nil, fmt.Errorf("failed to create category: %w", err)
	}

	// Get created category with parent info
	createdCategory, err := s.repo.GetByID(category.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get created category: %w", err)
	}

	return createdCategory, nil
}

func (s *categoryService) UpdateCategory(id uuid.UUID, req *domain.UpdateCategoryRequest) (*domain.Category, error) {
	// Check if category exists
	existing, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("category not found: %w", err)
	}

	// Validate: if parent_id provided, check if parent exists
	if req.ParentID != nil {
		// Prevent self-reference
		if *req.ParentID == id {
			return nil, fmt.Errorf("category cannot be its own parent")
		}

		_, err := s.repo.GetByID(*req.ParentID)
		if err != nil {
			return nil, fmt.Errorf("parent category not found")
		}
	}

	category := &domain.Category{
		ID:          id,
		ParentID:    req.ParentID,
		Code:        existing.Code, // Keep original code
		Name:        req.Name,
		Description: req.Description,
		IsActive:    req.IsActive,
	}

	err = s.repo.Update(category)
	if err != nil {
		return nil, fmt.Errorf("failed to update category: %w", err)
	}

	// Get updated category with parent info
	updatedCategory, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated category: %w", err)
	}

	return updatedCategory, nil
}

func (s *categoryService) DeleteCategory(id uuid.UUID) error {
	// Check if category exists
	_, err := s.repo.GetByID(id)
	if err != nil {
		return fmt.Errorf("category not found: %w", err)
	}

	err = s.repo.Delete(id)
	if err != nil {
		return fmt.Errorf("failed to delete category: %w", err)
	}
	return nil
}
