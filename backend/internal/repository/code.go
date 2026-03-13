package repository

import (
	"errors"

	"next-media/internal/database"
	"next-media/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CodeRepository struct{}

func NewCodeRepository() *CodeRepository {
	return &CodeRepository{}
}

func (r *CodeRepository) Create(productID uuid.UUID, code string, isWhitelist bool) (*model.Code, error) {
	c := &model.Code{
		ProductID:   productID,
		Code:        code,
		Status:      model.CodeStatusUnused,
		IsWhitelist: isWhitelist,
	}

	if err := database.DB.Create(c).Error; err != nil {
		return nil, err
	}

	return c, nil
}

func (r *CodeRepository) FindAll(productID *uuid.UUID, lastID *uuid.UUID, limit int) ([]model.Code, bool, error) {
	var codes []model.Code

	query := database.DB.Model(&model.Code{}).Order("created_at desc")
	if productID != nil {
		query = query.Where("product_id = ?", productID)
	}

	// 如果提供了 lastID，则从该ID之后开始查询
	if lastID != nil {
		// 先获取 lastID 对应的记录的创建时间
		var lastCode model.Code
		if err := database.DB.Where("id = ?", lastID).First(&lastCode).Error; err != nil {
			return nil, false, err
		}
		// 查询创建时间小于 lastCode.created_at 的记录
		query = query.Where("created_at < ?", lastCode.CreatedAt)
	}

	// 限制查询数量为 limit + 1，用于判断是否还有更多数据
	err := query.Limit(limit + 1).Find(&codes).Error
	if err != nil {
		return nil, false, err
	}

	// 判断是否还有更多数据
	hasMore := len(codes) > limit
	if hasMore {
		// 移除多余的记录
		codes = codes[:limit]
	}

	return codes, hasMore, nil
}

func (r *CodeRepository) FindByID(id uuid.UUID) (*model.Code, error) {
	var code model.Code
	err := database.DB.Where("id = ?", id).First(&code).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &code, nil
}

func (r *CodeRepository) FindByCode(code string) (*model.Code, error) {
	var c model.Code
	err := database.DB.Where("code = ?", code).First(&c).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

func (r *CodeRepository) Update(id uuid.UUID, status *string, isWhitelist *bool, hwid *string, note *string) (*model.Code, error) {
	code, err := r.FindByID(id)
	if err != nil {
		return nil, err
	}
	if code == nil {
		return nil, errors.New("code not found")
	}

	updates := map[string]interface{}{}
	if status != nil {
		updates["status"] = *status
	}
	if isWhitelist != nil {
		updates["is_whitelist"] = *isWhitelist
	}
	if hwid != nil {
		updates["hwid"] = *hwid
	}
	if note != nil {
		updates["note"] = *note
	}

	if len(updates) > 0 {
		if err := database.DB.Model(code).Updates(updates).Error; err != nil {
			return nil, err
		}
	}

	return code, nil
}

func (r *CodeRepository) UpdateHWID(id uuid.UUID, hwid string) error {
	return database.DB.Model(&model.Code{}).Where("id = ?", id).Updates(&model.Code{
		Status: model.CodeStatusUsed,
		HWID:   hwid,
	}).Error
}

func (r *CodeRepository) Delete(id uuid.UUID) error {
	return database.DB.Delete(&model.Code{}, id).Error
}

func (r *CodeRepository) FindByProductAndCode(productID uuid.UUID, code string) (*model.Code, error) {
	var c model.Code
	err := database.DB.Where("product_id = ? AND code = ?", productID, code).First(&c).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}
