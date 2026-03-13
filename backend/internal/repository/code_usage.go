package repository

import (
	"sort"
	"time"

	"next-media/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CodeUsageRepository struct {
	db *gorm.DB
}

func NewCodeUsageRepository(db *gorm.DB) *CodeUsageRepository {
	return &CodeUsageRepository{db: db}
}

func (r *CodeUsageRepository) IncrementUsage(productID uuid.UUID) error {
	today := time.Now().Truncate(24 * time.Hour)

	var usage model.CodeUsage
	result := r.db.Where("product_id = ? AND date = ?", productID, today).First(&usage)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			// Create new record
			usage = model.CodeUsage{
				ProductID: productID,
				Date:      today,
				Count:     1,
			}
			return r.db.Create(&usage).Error
		}
		return result.Error
	}

	// Update existing record
	usage.Count++
	return r.db.Save(&usage).Error
}

func (r *CodeUsageRepository) GetUsageStats(productID uuid.UUID, days int) ([]model.UsageStatsResponse, error) {
	startDate := time.Now().AddDate(0, 0, -days).Truncate(24 * time.Hour)

	var usages []model.CodeUsage
	result := r.db.Where("product_id = ? AND date >= ?", productID, startDate).Order("date ASC").Find(&usages)
	if result.Error != nil {
		return nil, result.Error
	}

	// Convert to response format
	stats := make([]model.UsageStatsResponse, len(usages))
	for i, usage := range usages {
		stats[i] = model.UsageStatsResponse{
			Date:  usage.Date.Format("2006-01-02"),
			Count: usage.Count,
		}
	}

	return stats, nil
}

func (r *CodeUsageRepository) GetAllProductsUsageStats(days int) ([]model.AllProductsUsageStatsResponse, error) {
	startDate := time.Now().AddDate(0, 0, -days).Truncate(24 * time.Hour)

	var usages []model.CodeUsage
	result := r.db.Where("date >= ?", startDate).Order("date ASC").Find(&usages)
	if result.Error != nil {
		return nil, result.Error
	}

	// Group by date
	dateMap := make(map[string]map[string]int)
	for _, usage := range usages {
		dateStr := usage.Date.Format("2006-01-02")
		if _, exists := dateMap[dateStr]; !exists {
			dateMap[dateStr] = make(map[string]int)
		}
		dateMap[dateStr][usage.ProductID.String()] = usage.Count
	}

	// Convert to response format
	var stats []model.AllProductsUsageStatsResponse
	for dateStr, products := range dateMap {
		stats = append(stats, model.AllProductsUsageStatsResponse{
			Time:     dateStr,
			Products: products,
		})
	}

	// Sort by date
	sort.Slice(stats, func(i, j int) bool {
		return stats[i].Time < stats[j].Time
	})

	return stats, nil
}
