package handler

import (
	"fmt"
	"net/http"

	"next-media/internal/model"
	"next-media/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CodeHandler struct {
	codeService *service.CodeService
}

func NewCodeHandler(codeService *service.CodeService) *CodeHandler {
	return &CodeHandler{codeService: codeService}
}

// GetAll godoc
// @Summary 获取验证码列表
// @Description 获取验证码列表，可按产品ID筛选，支持无限滚动加载
// @Tags 验证码管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param product_id query string false "产品ID"
// @Param last_id query string false "最后一条记录的ID，用于无限滚动加载"
// @Param limit query int false "每页数量，默认20"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /codes [get]
func (h *CodeHandler) GetAll(c *gin.Context) {
	productIDStr := c.Query("product_id")
	var productID *uuid.UUID

	if productIDStr != "" {
		id, err := uuid.Parse(productIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product_id"})
			return
		}
		productID = &id
	}

	lastIDStr := c.Query("last_id")
	var lastID *uuid.UUID

	if lastIDStr != "" {
		id, err := uuid.Parse(lastIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid last_id"})
			return
		}
		lastID = &id
	}

	limit := 20
	limitStr := c.Query("limit")
	if limitStr != "" {
		_, err := fmt.Sscanf(limitStr, "%d", &limit)
		if err != nil || limit <= 0 || limit > 100 {
			limit = 20
		}
	}

	codes, hasMore, err := h.codeService.GetAll(productID, lastID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"codes": codes,
		"has_more": hasMore,
		"limit": limit,
	})
}

// Generate godoc
// @Summary 批量生成验证码
// @Description 为指定产品批量生成验证码
// @Tags 验证码管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body model.GenerateCodesRequest true "生成验证码请求"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /codes/generate [post]
func (h *CodeHandler) Generate(c *gin.Context) {
	var req model.GenerateCodesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	productID, err := uuid.Parse(req.ProductID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product_id"})
		return
	}

	codes, err := h.codeService.Generate(productID, req.Count, req.IsWhitelist)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"codes": codes, "count": len(codes)})
}

// Update godoc
// @Summary 更新验证码
// @Description 更新验证码信息
// @Tags 验证码管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "验证码ID"
// @Param request body model.UpdateCodeRequest true "更新验证码请求"
// @Success 200 {object} model.Code
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /codes/{id} [put]
func (h *CodeHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req model.UpdateCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	code, err := h.codeService.Update(id, req.Status, req.IsWhitelist, req.HWID, req.Note)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, code)
}

// Delete godoc
// @Summary 删除验证码
// @Description 删除指定验证码
// @Tags 验证码管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "验证码ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /codes/{id} [delete]
func (h *CodeHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.codeService.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "code deleted"})
}

// GetUsageStats godoc
// @Summary 获取验证码使用统计
// @Description 获取指定产品或所有产品近n天的验证码使用统计
// @Tags 验证码管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param product_id query string false "产品ID，不提供则获取所有产品"
// @Param days query int false "天数，默认7天" default(7)
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /codes/usage [get]
func (h *CodeHandler) GetUsageStats(c *gin.Context) {
	productIDStr := c.Query("product_id")

	days := 7
	daysStr := c.Query("days")
	if daysStr != "" {
		_, err := fmt.Sscanf(daysStr, "%d", &days)
		if err != nil || days <= 0 {
			days = 7
		}
	}

	if productIDStr == "" {
		// Get all products usage stats
		stats, err := h.codeService.GetAllProductsUsageStats(days)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"stats": stats})
		return
	}

	// Get specific product usage stats
	productID, err := uuid.Parse(productIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product_id"})
		return
	}

	stats, err := h.codeService.GetUsageStats(productID, days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"stats": stats})
}
