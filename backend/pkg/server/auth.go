package server

import (
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"strings"

	"github.com/jianxcao/notify/backend/pkg/config"
	"github.com/jianxcao/notify/backend/pkg/logger"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware 认证中间件
type AuthMiddleware struct{}

// NewAuthMiddleware 创建认证中间件
func NewAuthMiddleware() *AuthMiddleware {
	return &AuthMiddleware{}
}

func constantTimeEquals(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// BasicAuthMiddleware 基础认证中间件（用于管理接口及日志流，支持 Authorization 头及 ?auth= 查询参数以兼容 EventSource）
func (am *AuthMiddleware) BasicAuthMiddleware() gin.HandlerFunc {
	username := config.EnvCfg.NOTIFY_USERNAME
	password := config.EnvCfg.NOTIFY_PASSWORD

	// 如果环境变量未设置，输出警告但允许无认证访问
	if username == "" || password == "" {
		logger.Warn("NOTIFY_USERNAME 和 NOTIFY_PASSWORD 环境变量未设置，管理接口将无需认证即可访问！这存在安全风险，建议在生产环境中设置这些环境变量")

		return func(c *gin.Context) {
			logger.Warn("无认证访问管理接口",
				"method", c.Request.Method,
				"path", c.Request.URL.Path)
			c.Next()
		}
	}

	return func(c *gin.Context) {
		var payload string
		auth := c.GetHeader("Authorization")
		if auth != "" {
			if !strings.HasPrefix(auth, "Basic ") {
				c.JSON(http.StatusUnauthorized, gin.H{
					"code":    "INVALID_AUTH_FORMAT",
					"message": "认证格式错误，请使用 Basic Auth",
				})
				c.Abort()
				return
			}
			payload = strings.TrimPrefix(auth, "Basic ")
		} else if queryAuth := c.Query("auth"); queryAuth != "" {
			payload = strings.TrimPrefix(queryAuth, "Basic ")
		} else {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    "AUTH_REQUIRED",
				"message": "需要认证，请提供 Authorization 头",
			})
			c.Abort()
			return
		}

		decoded, err := base64.StdEncoding.DecodeString(payload)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    "INVALID_AUTH_ENCODING",
				"message": "认证编码错误",
			})
			c.Abort()
			return
		}

		credentials := strings.SplitN(string(decoded), ":", 2)
		if len(credentials) != 2 || !constantTimeEquals(credentials[0], username) || !constantTimeEquals(credentials[1], password) {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    "INVALID_CREDENTIALS",
				"message": "用户名或密码错误",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// validateAppToken 验证应用Token（支持 Authorization: Bearer <token> 请求头及 ?token=<token> 查询参数）
func (am *AuthMiddleware) validateAppToken(r *http.Request, expectedToken string) bool {
	if expectedToken == "" {
		return false
	}

	if auth := strings.TrimSpace(r.Header.Get("Authorization")); strings.HasPrefix(auth, "Bearer ") {
		token := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
		if constantTimeEquals(token, expectedToken) {
			return true
		}
	}

	if queryToken := strings.TrimSpace(r.URL.Query().Get("token")); queryToken != "" {
		queryToken = strings.TrimSpace(strings.TrimPrefix(queryToken, "Bearer "))
		if constantTimeEquals(queryToken, expectedToken) {
			return true
		}
	}

	return false
}
