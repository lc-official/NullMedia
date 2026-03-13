package service

import (
	"errors"

	"next-media/internal/model"
	"next-media/internal/repository"
	"next-media/internal/utils"

	"github.com/google/uuid"
)

type CodeService struct {
	repo        *repository.CodeRepository
	productRepo *repository.ProductRepository
	usageRepo   *repository.CodeUsageRepository
}

func NewCodeService(repo *repository.CodeRepository, productRepo *repository.ProductRepository, usageRepo *repository.CodeUsageRepository) *CodeService {
	return &CodeService{repo: repo, productRepo: productRepo, usageRepo: usageRepo}
}

func (s *CodeService) Generate(productID uuid.UUID, count int, isWhitelist bool) ([]model.Code, error) {
	product, err := s.productRepo.FindByID(productID)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, errors.New("product not found")
	}

	var codes []model.Code
	for i := 0; i < count; i++ {
		codeStr, err := utils.GenerateCode()
		if err != nil {
			return nil, err
		}

		code, err := s.repo.Create(productID, codeStr, isWhitelist)
		if err != nil {
			continue
		}
		codes = append(codes, *code)
	}

	return codes, nil
}

func (s *CodeService) GetAll(productID *uuid.UUID, lastID *uuid.UUID, limit int) ([]model.Code, bool, error) {
	return s.repo.FindAll(productID, lastID, limit)
}

func (s *CodeService) GetByID(id uuid.UUID) (*model.Code, error) {
	return s.repo.FindByID(id)
}

func (s *CodeService) Update(id uuid.UUID, status *string, isWhitelist *bool, hwid *string, note *string) (*model.Code, error) {
	return s.repo.Update(id, status, isWhitelist, hwid, note)
}

func (s *CodeService) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}

func (s *CodeService) GetUsageStats(productID uuid.UUID, days int) ([]model.UsageStatsResponse, error) {
	return s.usageRepo.GetUsageStats(productID, days)
}

func (s *CodeService) GetAllProductsUsageStats(days int) ([]model.AllProductsUsageStatsResponse, error) {
	return s.usageRepo.GetAllProductsUsageStats(days)
}

func (s *CodeService) Hash(productID, codeStr, hwid, nonce string) string {
	hashStr := utils.Hash(productID + codeStr + hwid + nonce)
	return hashStr
}

func (s *CodeService) Verify(productID uuid.UUID, codeStr, hwid, nonce, hash string) (*model.VerifyResponse, error) {
	code, err := s.repo.FindByProductAndCode(productID, codeStr)
	if err != nil {
		return nil, err
	}

	if code == nil {
		return &model.VerifyResponse{
			Success: false,
			Message: "invalid code",
		}, nil
	}

	if code.Status == model.CodeStatusBanned {
		return &model.VerifyResponse{
			Success: false,
			Message: "code is banned",
		}, nil
	}

	if code.IsWhitelist {
		// Increment usage count
		err = s.usageRepo.IncrementUsage(productID)
		if err != nil {
			// Log error but don't fail verification
			// TODO: Add logging
		}
		return &model.VerifyResponse{
			Success: true,
			Message: "verification successful (whitelist)",
		}, nil
	}

	if code.HWID == "" {
		err = s.repo.UpdateHWID(code.ID, hwid)
		if err != nil {
			return nil, err
		}
		// Increment usage count
		err = s.usageRepo.IncrementUsage(productID)
		if err != nil {
			// Log error but don't fail verification
			// TODO: Add logging
		}
		return &model.VerifyResponse{
			Success: true,
			Message: "verification successful, hwid bound",
		}, nil
	}

	if code.HWID != hwid {
		return &model.VerifyResponse{
			Success: false,
			Message: "hwid mismatch",
		}, nil
	}

	hashStr := s.Hash(productID.String(), codeStr, hwid, nonce)
	if hash != hashStr {
		return &model.VerifyResponse{
			Success: false,
			Message: "hash mismatch",
		}, nil
	}

	// Increment usage count
	err = s.usageRepo.IncrementUsage(productID)
	if err != nil {
		// Log error but don't fail verification
		// TODO: Add logging
	}

	return &model.VerifyResponse{
		Success: true,
		Message: "verification successful",
	}, nil
}
