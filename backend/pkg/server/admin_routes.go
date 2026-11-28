package server

import (
	"fmt"
	"net/http"

	"github.com/jianxcao/notify/backend/pkg/config"

	"github.com/gin-gonic/gin"
)

// findAppByID 根据 appID 查找应用配置和对应的 map key
func (s *HTTPServer) findAppByID(appID string) (config.NotificationApp, string, bool) {
	return s.configManager.GetAppByID(appID)
}

// setupAdminRoutes 设置管理相关路由
func (s *HTTPServer) setupAdminRoutes(api *gin.RouterGroup) {
	admin := api.Group("/admin", s.authMiddleware.BasicAuthMiddleware())
	{
		s.setupAppManagementRoutes(admin)
		s.setupTemplateManagementRoutes(admin)
		s.setupNotifierManagementRoutes(admin)
		s.setupPluginManagementRoutes(admin)
	}
}

func (s *HTTPServer) setupAppManagementRoutes(admin *gin.RouterGroup) {
	apps := admin.Group("/apps")
	{
		apps.GET("", s.handleGetApps)
		apps.POST("", s.handleCreateApp)
		apps.GET("/:appid", s.handleGetAppConfig)
		apps.PUT("/:appid", s.handleUpdateAppConfig)
		apps.DELETE("/:appid", s.handleDeleteApp)
	}
}

func (s *HTTPServer) setupNotifierManagementRoutes(admin *gin.RouterGroup) {
	notifiers := admin.Group("/notifiers")
	{
		notifiers.GET("", s.handleGetNotifiers)
		notifiers.GET("/:notifier", s.handleGetNotifierConfig)
		notifiers.PUT("/:notifier", s.handleUpdateNotifierConfig)
		notifiers.DELETE("/:notifier", s.handleDeleteNotifier)
	}
}

func (s *HTTPServer) setupTemplateManagementRoutes(admin *gin.RouterGroup) {
	templates := admin.Group("/templates")
	{
		templates.GET("", s.handleGetTemplates)
		templates.GET("/:templateId", s.handleGetTemplate)
		templates.POST("", s.handleCreateTemplate)
		templates.PUT("/:templateId", s.handleUpdateTemplate)
		templates.DELETE("/:templateId", s.handleDeleteTemplate)
	}
}

// handleGetApps 获取所有通知应用
func (s *HTTPServer) handleGetApps(c *gin.Context) {
	apps := s.app.GetNotificationApps()
	c.JSON(http.StatusOK, NewSuccessRes(apps))
}

// handleGetAppConfig 获取单个应用配置
func (s *HTTPServer) handleGetAppConfig(c *gin.Context) {
	appID := c.Param("appid")

	app, _, found := s.findAppByID(appID)
	if !found {
		c.JSON(http.StatusOK, NewErrorRes(APP_NOT_FOUND, fmt.Sprintf("应用 %s 不存在", appID)))
		return
	}

	c.JSON(http.StatusOK, NewSuccessRes(app))
}

// handleUpdateAppConfig 更新应用配置
func (s *HTTPServer) handleUpdateAppConfig(c *gin.Context) {
	appID := c.Param("appid")

	var updateReq config.NotificationApp
	if err := c.ShouldBindJSON(&updateReq); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorRes(PARAM_ERROR, "解析请求失败"))
		return
	}

	updateReq.AppID = appID

	if err := s.configManager.UpdateAppConfig(updateReq); err != nil {
		c.JSON(http.StatusOK, NewErrorRes(APP_CONFIG_ERROR, "更新应用配置失败"))
		return
	}

	s.app.InitNotifiers()
	c.JSON(http.StatusOK, NewSuccessRes(updateReq))
}

// handleCreateApp 创建新应用
func (s *HTTPServer) handleCreateApp(c *gin.Context) {
	var createReq config.NotificationApp

	if err := c.ShouldBindJSON(&createReq); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorRes(PARAM_ERROR, "解析请求失败"))
		return
	}

	if createReq.AppID == "" {
		c.JSON(http.StatusBadRequest, NewErrorRes(PARAM_ERROR, "app_id 字段不能为空"))
		return
	}

	if _, _, found := s.findAppByID(createReq.AppID); found {
		c.JSON(http.StatusOK, NewErrorRes(APP_ALREADY_EXISTS, fmt.Sprintf("应用 %s 已存在", createReq.AppID)))
		return
	}

	if err := s.configManager.CreateApp(createReq.AppID, createReq); err != nil {
		if err.Error() == fmt.Sprintf("应用 %s 已存在", createReq.AppID) {
			c.JSON(http.StatusOK, NewErrorRes(APP_ALREADY_EXISTS, err.Error()))
		} else {
			c.JSON(http.StatusOK, NewErrorRes(APP_CONFIG_ERROR, "创建应用失败"))
		}
		return
	}

	s.app.InitNotifiers()
	c.JSON(http.StatusCreated, NewSuccessRes(createReq))
}

// handleDeleteApp 删除应用
func (s *HTTPServer) handleDeleteApp(c *gin.Context) {
	appID := c.Param("appid")

	_, mapKey, found := s.findAppByID(appID)
	if !found {
		c.JSON(http.StatusOK, NewErrorRes(APP_NOT_FOUND, fmt.Sprintf("应用 %s 不存在", appID)))
		return
	}

	if err := s.configManager.DeleteApp(mapKey); err != nil {
		c.JSON(http.StatusOK, NewErrorRes(APP_CONFIG_ERROR, "删除应用失败"))
		return
	}

	s.app.InitNotifiers()
	c.JSON(http.StatusOK, NewSuccessRes(fmt.Sprintf("应用 %s 删除成功", appID)))
}

// ===== 模板管理接口处理函数 =====

func (s *HTTPServer) handleGetTemplates(c *gin.Context) {
	c.JSON(http.StatusOK, NewSuccessRes(s.configManager.GetTemplates()))
}

func (s *HTTPServer) handleGetTemplate(c *gin.Context) {
	templateId := c.Param("templateId")

	template, exists := s.configManager.GetTemplate(templateId)
	if !exists {
		c.JSON(http.StatusOK, NewErrorRes(TEMPLATE_NOT_FOUND, fmt.Sprintf("模板 %s 不存在", templateId)))
		return
	}

	c.JSON(http.StatusOK, NewSuccessRes(template))
}

func (s *HTTPServer) handleCreateTemplate(c *gin.Context) {
	var createReq config.MessageTemplate

	if err := c.ShouldBindJSON(&createReq); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorRes(PARAM_ERROR, "解析请求失败"))
		return
	}

	if createReq.ID == "" {
		c.JSON(http.StatusBadRequest, NewErrorRes(PARAM_ERROR, "template_id 字段不能为空"))
		return
	}

	if _, exists := s.configManager.GetTemplate(createReq.ID); exists {
		c.JSON(http.StatusOK, NewErrorRes(TEMPLATE_ALREADY_EXISTS, fmt.Sprintf("模板 %s 已存在", createReq.ID)))
		return
	}

	if err := s.configManager.CreateTemplate(createReq.ID, createReq); err != nil {
		if err.Error() == fmt.Sprintf("模板 %s 已存在", createReq.ID) {
			c.JSON(http.StatusOK, NewErrorRes(TEMPLATE_ALREADY_EXISTS, err.Error()))
		} else {
			c.JSON(http.StatusOK, NewErrorRes(TEMPLATE_CONFIG_ERROR, "创建模板失败"))
		}
		return
	}

	c.JSON(http.StatusCreated, NewSuccessRes(createReq))
}

func (s *HTTPServer) handleUpdateTemplate(c *gin.Context) {
	templateId := c.Param("templateId")

	if _, exists := s.configManager.GetTemplate(templateId); !exists {
		c.JSON(http.StatusOK, NewErrorRes(TEMPLATE_NOT_FOUND, fmt.Sprintf("模板 %s 不存在", templateId)))
		return
	}

	var updateReq config.MessageTemplate
	if err := c.ShouldBindJSON(&updateReq); err != nil {
		c.JSON(http.StatusOK, NewErrorRes(PARAM_ERROR, "解析请求失败"))
		return
	}
	updateReq.ID = templateId

	if err := s.configManager.UpdateTemplate(templateId, updateReq); err != nil {
		c.JSON(http.StatusOK, NewErrorRes(TEMPLATE_CONFIG_ERROR, "更新模板配置失败"))
		return
	}

	s.app.InvalidateTemplateCache()
	c.JSON(http.StatusOK, NewSuccessRes(updateReq))
}

func (s *HTTPServer) handleDeleteTemplate(c *gin.Context) {
	templateId := c.Param("templateId")

	if _, exists := s.configManager.GetTemplate(templateId); !exists {
		c.JSON(http.StatusOK, NewErrorRes(TEMPLATE_NOT_FOUND, fmt.Sprintf("模板 %s 不存在", templateId)))
		return
	}

	appsUsingTemplate := s.configManager.GetAppsUsingTemplate(templateId)
	if len(appsUsingTemplate) > 0 {
		c.JSON(http.StatusOK, NewErrorRes(TEMPLATE_ALREADY_EXISTS, fmt.Sprintf("模板 %s 正在被以下应用使用，不能删除: %v", templateId, appsUsingTemplate)))
		return
	}

	if err := s.configManager.DeleteTemplate(templateId); err != nil {
		c.JSON(http.StatusOK, NewErrorRes(TEMPLATE_CONFIG_ERROR, "删除模板失败"))
		return
	}

	s.app.InvalidateTemplateCache()
	c.JSON(http.StatusOK, NewSuccessRes(fmt.Sprintf("模板 %s 删除成功", templateId)))
}

// ===== 通知服务管理接口处理函数 =====

func (s *HTTPServer) handleGetNotifiers(c *gin.Context) {
	c.JSON(http.StatusOK, NewSuccessRes(s.configManager.GetNotifiers()))
}

type NotifierConfigResponse struct {
	InstanceName string                 `json:"instanceName"`
	Type         config.NotifiersType   `json:"type"`
	Enabled      bool                   `json:"enabled"`
	Config       map[string]interface{} `json:"config"`
}

func (s *HTTPServer) handleGetNotifierConfig(c *gin.Context) {
	instanceName := c.Param("notifier")

	notifierInstance, exists := s.configManager.GetNotifier(instanceName)
	if !exists {
		c.JSON(http.StatusOK, NewErrorRes(NOTIFIER_NOT_FOUND, fmt.Sprintf("通知服务实例 %s 不存在", instanceName)))
		return
	}

	safeConfig := make(map[string]interface{}, len(notifierInstance.Config))
	for key, value := range notifierInstance.Config {
		switch key {
		case "secret", "app_secret", "bot_token", "access_token", "key":
			safeConfig[key] = "***"
		default:
			safeConfig[key] = value
		}
	}

	responseData := NotifierConfigResponse{
		InstanceName: instanceName,
		Type:         notifierInstance.Type,
		Enabled:      notifierInstance.Enabled,
		Config:       safeConfig,
	}

	c.JSON(http.StatusOK, NewSuccessRes(responseData))
}

func (s *HTTPServer) handleUpdateNotifierConfig(c *gin.Context) {
	instanceName := c.Param("notifier")

	var updateReq config.NotifierInstance
	if err := c.ShouldBindJSON(&updateReq); err != nil {
		c.JSON(http.StatusBadRequest, NewErrorRes(PARAM_ERROR, "解析请求失败"))
		return
	}

	if err := s.configManager.UpsertNotifier(instanceName, updateReq); err != nil {
		c.JSON(http.StatusOK, NewErrorRes(NOTIFIER_CONFIG_ERROR, "更新通知服务实例配置失败"))
		return
	}

	s.app.InitNotifiers()
	c.JSON(http.StatusOK, NewSuccessRes(updateReq))
}

type NotifierDeleteResponse struct {
	Message   string   `json:"message"`
	UsingApps []string `json:"usingApps"`
}

func (s *HTTPServer) handleDeleteNotifier(c *gin.Context) {
	instanceName := c.Param("notifier")

	if _, exists := s.configManager.GetNotifier(instanceName); !exists {
		c.JSON(http.StatusOK, NewErrorRes(NOTIFIER_NOT_FOUND, fmt.Sprintf("通知服务实例 %s 不存在", instanceName)))
		return
	}

	usingApps := s.configManager.GetAppsUsingNotifier(instanceName)
	if len(usingApps) > 0 {
		responseData := NotifierDeleteResponse{
			Message:   fmt.Sprintf("无法删除通知服务实例 %s，以下应用正在使用", instanceName),
			UsingApps: usingApps,
		}
		c.JSON(http.StatusOK, NewErrorRes(NOTIFIER_IN_USE, responseData.Message))
		return
	}

	if err := s.configManager.DeleteNotifier(instanceName); err != nil {
		c.JSON(http.StatusOK, NewErrorRes(NOTIFIER_CONFIG_ERROR, "删除通知服务实例失败"))
		return
	}

	s.app.InitNotifiers()
	c.JSON(http.StatusOK, NewSuccessRes(fmt.Sprintf("通知服务实例 %s 删除成功", instanceName)))
}
