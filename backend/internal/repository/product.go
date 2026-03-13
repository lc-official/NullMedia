package repository

import (
	"errors"

	"next-media/internal/database"
	"next-media/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ProductRepository struct{}

func NewProductRepository() *ProductRepository {
	return &ProductRepository{}
}

func (r *ProductRepository) Create(name, description string) (*model.Product, error) {
	product := &model.Product{
		Name:        name,
		Description: description,
		Status:      true,
	}

	if err := database.DB.Create(product).Error; err != nil {
		return nil, err
	}

	return product, nil
}

func (r *ProductRepository) FindAll() ([]model.Product, error) {
	var products []model.Product
	err := database.DB.Order("created_at desc").Find(&products).Error
	return products, err
}

func (r *ProductRepository) FindByID(id uuid.UUID) (*model.Product, error) {
	var product model.Product
	err := database.DB.Where("id = ?", id).First(&product).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &product, nil
}

func (r *ProductRepository) Update(id uuid.UUID, name, description string, status *bool) (*model.Product, error) {
	product, err := r.FindByID(id)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, errors.New("product not found")
	}

	updates := map[string]interface{}{}
	if name != "" {
		updates["name"] = name
	}
	if description != "" {
		updates["description"] = description
	}
	if status != nil {
		updates["status"] = *status
	}

	if len(updates) > 0 {
		if err := database.DB.Model(product).Updates(updates).Error; err != nil {
			return nil, err
		}
	}

	return product, nil
}

func (r *ProductRepository) Delete(id uuid.UUID) error {
	return database.DB.Delete(&model.Product{}, id).Error
}
