package server

import (
	"fmt"
	"net/http"
	"sort"

	"github.com/jianxcao/notify/backend/pkg/config"

	"github.com/gin-gonic/gin"
)

// setupHealthRoutes 设置健康检查路由
func (s *HTTPServer) setupHealthRoutes(api *gin.RouterGroup) {
	api.GET("/health", s.handleHealth)
	api.HEAD("/health", s.handleHealth)
}

type SupportedApp struct {
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Endpoint    string `json:"endpoint"`
	AuthEnabled bool   `json:"authEnabled"`
}

type AdminEndpoints struct {
	Apps      string `json:"apps"`
	Notifiers string `json:"notifiers"`
	Config    string `json:"config"`
}

type HealthData struct {
	Status            string         `json:"status"`
	SupportedApps     []SupportedApp `json:"supportedApps"`
	AdminEndpoints    AdminEndpoints `json:"adminEndpoints"`
	AdminAuthRequired bool           `json:"adminAuthRequired"`
	Version           string         `json:"version"`
}

// handleHealth 健康检查
func (s *HTTPServer) handleHealth(c *gin.Context) {
	if err := s.app.ValidateConfig(); err != nil {
		c.JSON(http.StatusServiceUnavailable, NewErrorRes(HEALTH_CHECK_FAILED, err.Error()))
		return
	}

	apps := s.configManager.GetNotificationApps()
	supportedApps := make([]SupportedApp, 0, len(apps))
	for _, appConfig := range apps {
		if appConfig.Enabled {
			authEnabled := false
			if appConfig.Auth != nil {
				authEnabled = appConfig.Auth.Enabled
			}

			supportedApps = append(supportedApps, SupportedApp{
				Name:        appConfig.AppID,
				DisplayName: appConfig.Name,
				Endpoint:    fmt.Sprintf("/api/v1/notify/%s", appConfig.AppID),
				AuthEnabled: authEnabled,
			})
		}
	}
	sort.Slice(supportedApps, func(i, j int) bool {
		return supportedApps[i].Name < supportedApps[j].Name
	})

	adminAuthRequired := config.EnvCfg.NOTIFY_USERNAME != "" && config.EnvCfg.NOTIFY_PASSWORD != ""

	healthData := HealthData{
		Status:            "healthy",
		SupportedApps:     supportedApps,
		AdminAuthRequired: adminAuthRequired,
		AdminEndpoints: AdminEndpoints{
			Apps:      "/api/v1/admin/apps",
			Notifiers: "/api/v1/admin/notifiers",
			Config:    "/api/v1/admin/config",
		},
		Version: config.EnvCfg.VERSION,
	}

	c.JSON(http.StatusOK, NewSuccessRes(healthData))
}
