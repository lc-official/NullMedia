package handler

import (
	"net/http"

	"next-media/internal/model"
	"next-media/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SecurityHandler struct {
	rsaService  *service.RSAService
	codeService *service.CodeService
}

func NewSecurityHandler(rsaService *service.RSAService, codeService *service.CodeService) *SecurityHandler {
	return &SecurityHandler{rsaService: rsaService, codeService: codeService}
}

// GetPublicKey godoc
// @Summary 获取RSA公钥
// @Description 获取用于加密验证请求的RSA公钥
// @Tags 安全API
// @Accept json
// @Produce json
// @Success 200 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /security/public-key [get]
func (h *SecurityHandler) GetPublicKey(c *gin.Context) {
	publicKey, err := h.rsaService.GetPublicKeyPEM()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"public_key": publicKey})
}

// Verify godoc
// @Summary 验证验证码
// @Description 使用RSA加密数据验证验证码（需先用公钥加密请求数据）
// @Tags 安全API
// @Accept json
// @Produce json
// @Param request body model.VerifyRequest true "验证请求（RSA加密）"
// @Success 200 {object} model.VerifyResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /security/verify [post]
func (h *SecurityHandler) Verify(c *gin.Context) {
	var req model.VerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	productID, err := uuid.Parse(req.ProductID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product_id"})
		return
	}

	result, err := h.codeService.Verify(productID, req.Code, req.HWID, req.NOnce, req.Hash)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
