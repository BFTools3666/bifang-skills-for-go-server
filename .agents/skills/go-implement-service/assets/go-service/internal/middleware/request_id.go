package middleware

import (
	"regexp"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"project_id/internal/constant"
	"project_id/internal/pkg/contextx"
)

// validRequestID 只接受长度有界、可安全回显的客户端请求 ID。
var validRequestID = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)

// RequestID 回显合法的客户端请求 ID，否则生成新 ID，并写入上下文与响应头。
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader(constant.RequestIDHeader)
		if !validRequestID.MatchString(requestID) {
			requestID = uuid.NewString()
		}
		c.Request = c.Request.WithContext(contextx.SetRequestID(c.Request.Context(), requestID))
		c.Writer.Header().Set(constant.RequestIDHeader, requestID)
		// 所有响应都禁止浏览器嗅探内容类型。
		c.Writer.Header().Set("X-Content-Type-Options", "nosniff")
		c.Next()
	}
}
