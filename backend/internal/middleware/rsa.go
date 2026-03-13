package middleware

import (
	"bytes"
	"io"
	"net/http"

	"next-media/internal/service"

	"github.com/gin-gonic/gin"
)

type rsaWriter struct {
	gin.ResponseWriter
	rsaService *service.RSAService
}

func (w *rsaWriter) Write(p []byte) (n int, err error) {
	if w.ResponseWriter.Status() != http.StatusOK {
		return w.ResponseWriter.Write(p)
	}
	encryptedData, err := w.rsaService.Encrypt(p)
	if err != nil {
		return 0, err
	}
	return w.ResponseWriter.Write([]byte(encryptedData))
}

func RSAMiddleware(rsaService *service.RSAService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method != http.MethodPost {
			c.Next()
			return
		}
		c.Writer = &rsaWriter{
			ResponseWriter: c.Writer,
			rsaService:     rsaService,
		}
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read request body"})
			c.Abort()
			return
		}
		if len(body) > 0 {
			decryptedData, err := rsaService.Decrypt(string(body))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to decrypt data"})
				c.Abort()
				return
			}
			println(string(decryptedData))
			c.Request.Body = io.NopCloser(bytes.NewReader(decryptedData))
		}
		c.Next()
	}
}
