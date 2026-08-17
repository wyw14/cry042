package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"time"
)

func RequestContext(timeout time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		b := make([]byte, 8)
		_, _ = rand.Read(b)
		id := hex.EncodeToString(b)
		c.Set("request_id", id)
		c.Header("X-Request-ID", id)
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Access-Control-Allow-Origin", "http://localhost:5173")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(204)
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
		defer cancel()
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
func Recovery(log *zap.Logger) gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, v any) {
		log.Error("panic", zap.Any("recovered", v), zap.String("request_id", c.GetString("request_id")))
		c.AbortWithStatusJSON(500, gin.H{"code": "INTERNAL", "message": "服务内部错误", "request_id": c.GetString("request_id")})
	})
}
