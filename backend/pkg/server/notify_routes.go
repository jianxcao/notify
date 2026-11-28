package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/jianxcao/notify/backend/pkg/config"
	"github.com/jianxcao/notify/backend/pkg/logger"

	"github.com/gin-gonic/gin"
)

// setupNotifyRoutes 设置通知相关路由
func (s *HTTPServer) setupNotifyRoutes(api *gin.RouterGroup) {
	notify := api.Group("/notify")
	{
		notify.POST("/:appid", s.appAuthMiddleware(), s.handleSendNotification)
		notify.GET("/:appid", s.appAuthMiddleware(), s.handleSendNotificationByQuery)
		notify.PUT("/:appid", s.appAuthMiddleware(), s.handleSendNotification)
	}
}

// appAuthMiddleware 应用认证中间件（基于路径参数）
func (s *HTTPServer) appAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		appID := c.Param("appid")

		appConfig, mapKey, found := s.configManager.GetAppByID(appID)
		if !found {
			c.JSON(http.StatusNotFound, NewErrorRes(APP_NOT_FOUND, fmt.Sprintf("应用 %s 不存在", appID)))
			c.Abort()
			return
		}

		if !appConfig.Enabled {
			c.JSON(http.StatusForbidden, NewErrorRes(APP_DISABLED, fmt.Sprintf("应用 %s 未启用", appID)))
			c.Abort()
			return
		}

		if appConfig.Auth != nil && appConfig.Auth.Enabled {
			if !s.authMiddleware.validateAppToken(c.Request, appConfig.Auth.Token) {
				c.JSON(http.StatusForbidden, NewErrorRes(AUTH_ERROR, "认证失败"))
				c.Abort()
				return
			}
		}

		c.Set("appID", appID)
		c.Set("appConfig", appConfig)
		c.Set("mapKey", mapKey)
		c.Next()
	}
}

// NotificationSendResponseData 通知发送响应数据结构体（驼峰命名）
type NotificationSendResponseData struct {
	AppName string `json:"appName"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Level   string `json:"level"`
	Image   string `json:"image"`
	URL     string `json:"url"`
	Method  string `json:"method"`
}

// unwrapDataJSON 兼容 Emby 等在表单 data 字段中包裹完整 JSON 对象载荷的场景
func unwrapDataJSON(rawData map[string]interface{}) {
	dataStr, ok := rawData["data"].(string)
	if !ok {
		return
	}
	trimmed := strings.TrimSpace(dataStr)
	if !strings.HasPrefix(trimmed, "{") || !strings.HasSuffix(trimmed, "}") {
		return
	}
	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(trimmed), &parsed); err == nil {
		for k, v := range parsed {
			if _, exists := rawData[k]; !exists {
				rawData[k] = v
			}
		}
	}
}

// handleSendNotification 发送通知 (POST/PUT /notify/:appid)
func (s *HTTPServer) handleSendNotification(c *gin.Context) {
	appConfig := c.MustGet("appConfig").(config.NotificationApp)
	contentType := strings.ToLower(c.Request.Header.Get("Content-Type"))
	logger.Debug("请求头", "contentType", contentType)

	rawData := make(map[string]interface{})

	if strings.Contains(contentType, "multipart/form-data") {
		// 必须在读取 c.Request.Body 之前调用 ParseMultipartForm，否则 Body 流已被耗尽会导致 EOF
		if err := c.Request.ParseMultipartForm(32 << 20); err != nil {
			logger.Error("解析 multipart/form-data 失败", "error", err)
			c.JSON(http.StatusBadRequest, NewErrorRes(PARAM_ERROR, "解析 multipart/form-data 失败"))
			return
		}
		if c.Request.MultipartForm != nil && c.Request.MultipartForm.Value != nil {
			for key, values := range c.Request.MultipartForm.Value {
				if len(values) > 0 {
					rawData[key] = values[0]
				}
			}
			unwrapDataJSON(rawData)
		}
	} else {
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			logger.Error("读取请求体失败", "error", err)
			c.JSON(http.StatusBadRequest, NewErrorRes(PARAM_ERROR, "读取请求体失败"))
			return
		}
		logger.Debug("请求体", "body", string(body))

		if strings.Contains(contentType, "application/x-www-form-urlencoded") {
			formData, err := url.ParseQuery(string(body))
			if err != nil {
				logger.Error("解析表单请求失败", "error", err)
				c.JSON(http.StatusBadRequest, NewErrorRes(PARAM_ERROR, "解析请求失败"))
				return
			}
			for key, values := range formData {
				if len(values) > 0 {
					rawData[key] = values[0]
				}
			}
			unwrapDataJSON(rawData)
		} else if len(bytes.TrimSpace(body)) > 0 {
			if err := json.Unmarshal(body, &rawData); err != nil {
				logger.Error("解析 JSON 请求失败", "error", err)
				c.JSON(http.StatusBadRequest, NewErrorRes(PARAM_ERROR, "解析请求失败"))
				return
			}
		}
	}

	// 补充 URL 查询参数中未在 Body 出现的字段（排除认证参数 token）
	for key, values := range c.Request.URL.Query() {
		if key == "token" {
			continue
		}
		if _, exists := rawData[key]; !exists && len(values) > 0 {
			rawData[key] = values[0]
		}
	}

	logger.Debug("发送通知原始参数", "data", rawData)

	if err := s.app.Send(c.Request.Context(), appConfig, &rawData); err != nil {
		logger.Error("发送通知失败", "error", err)
		c.JSON(http.StatusOK, NewErrorRes(NOTIFICATION_SEND_FAILED, err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessRes(map[string]interface{}{
		"appName": appConfig.Name,
		"method":  c.Request.Method,
	}))
}

// handleSendNotificationByQuery 发送通知 (GET /notify/:appid) - 从query参数获取
func (s *HTTPServer) handleSendNotificationByQuery(c *gin.Context) {
	appConfig := c.MustGet("appConfig").(config.NotificationApp)
	rawData := make(map[string]interface{})
	for key, values := range c.Request.URL.Query() {
		if key == "token" {
			continue
		}
		if len(values) > 0 {
			rawData[key] = values[0]
		}
	}
	logger.Debug("发送通知原始参数", "data", rawData)

	if err := s.app.Send(c.Request.Context(), appConfig, &rawData); err != nil {
		logger.Error("发送通知失败", "error", err)
		c.JSON(http.StatusOK, NewErrorRes(NOTIFICATION_SEND_FAILED, err.Error()))
		return
	}

	c.JSON(http.StatusOK, NewSuccessRes(map[string]interface{}{
		"appName": appConfig.Name,
		"method":  "GET",
	}))
}
