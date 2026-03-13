package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CodeStatus string

const (
	CodeStatusUnused CodeStatus = "unused"
	CodeStatusUsed   CodeStatus = "used"
	CodeStatusBanned CodeStatus = "banned"
)

type Code struct {
	ID          uuid.UUID      `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	ProductID   uuid.UUID      `json:"product_id" gorm:"type:uuid;not null;index"`
	Product     *Product       `json:"product,omitempty" gorm:"foreignKey:ProductID"`
	Code        string         `json:"code" gorm:"type:varchar(50);uniqueIndex;not null"`
	HWID        string         `json:"hwid,omitempty" gorm:"type:varchar(255)"`
	Status      CodeStatus     `json:"status" gorm:"type:varchar(20);default:'unused'"`
	IsWhitelist bool           `json:"is_whitelist" gorm:"default:false"`
	Note        string         `json:"note,omitempty" gorm:"type:text"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

func (Code) TableName() string {
	return "codes"
}

func (c *Code) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}

type GenerateCodesRequest struct {
	ProductID   string `json:"product_id" binding:"required,uuid"`
	Count       int    `json:"count" binding:"required,min=1,max=1000"`
	IsWhitelist bool   `json:"is_whitelist"`
}

type UpdateCodeRequest struct {
	Status      *string `json:"status"`
	IsWhitelist *bool   `json:"is_whitelist"`
	HWID        *string `json:"hwid"`
	Note        *string `json:"note"`
}

type VerifyRequest struct {
	ProductID string `json:"product" binding:"required,uuid"`
	Code      string `json:"code"`
	HWID      string `json:"hwid"`
	NOnce     string `json:"nonce" binding:"required"`
	Hash      string `json:"hash" binding:"required"`
}

type VerifyResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type CodeUsage struct {
	ID        uuid.UUID      `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	ProductID uuid.UUID      `json:"product_id" gorm:"type:uuid;not null;index"`
	Product   *Product       `json:"product,omitempty" gorm:"foreignKey:ProductID"`
	Date      time.Time      `json:"date" gorm:"type:date;not null;index"`
	Count     int            `json:"count" gorm:"default:0"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

func (CodeUsage) TableName() string {
	return "code_usages"
}

func (c *CodeUsage) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}

type UsageStatsResponse struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

type AllProductsUsageStatsResponse struct {
	Time     string         `json:"time"`
	Products map[string]int `json:"products"`
}
