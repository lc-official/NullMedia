package service

import (
	"next-media/internal/model"
	"next-media/internal/repository"

	"github.com/google/uuid"
)

type ProductService struct {
	repo *repository.ProductRepository
}

func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) Create(name, description string) (*model.Product, error) {
	return s.repo.Create(name, description)
}

func (s *ProductService) GetAll() ([]model.Product, error) {
	return s.repo.FindAll()
}

func (s *ProductService) GetByID(id uuid.UUID) (*model.Product, error) {
	return s.repo.FindByID(id)
}

func (s *ProductService) Update(id uuid.UUID, name, description string, status *bool) (*model.Product, error) {
	return s.repo.Update(id, name, description, status)
}

func (s *ProductService) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}
