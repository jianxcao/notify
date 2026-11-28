package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/jianxcao/notify/backend/pkg/app"
	"github.com/jianxcao/notify/backend/pkg/config"
	"github.com/jianxcao/notify/backend/pkg/logger"

	"github.com/gin-gonic/gin"
)

// HTTPServer HTTP服务器
type HTTPServer struct {
	app            *app.NotificationApp
	router         *gin.Engine
	server         *http.Server
	authMiddleware *AuthMiddleware
	configManager  *config.ConfigManager
}

// NewHTTPServer 创建HTTP服务器
func NewHTTPServer(notificationApp *app.NotificationApp, addr string, configManager *config.ConfigManager, configFile string) *HTTPServer {
	gin.SetMode(gin.ReleaseMode)

	server := &HTTPServer{
		app:            notificationApp,
		router:         gin.New(),
		authMiddleware: NewAuthMiddleware(),
		configManager:  configManager,
	}

	// 添加中间件
	server.router.Use(gin.Logger())
	server.router.Use(gin.Recovery())
	server.router.Use(server.corsMiddleware())

	// 设置路由
	server.setupRoutes()

	server.server = &http.Server{
		Addr:    addr,
		Handler: server.router,
	}

	// 记录支持的应用端点
	server.logSupportedApps()

	return server
}

// corsMiddleware CORS中间件
func (s *HTTPServer) corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// setupRoutes 设置所有路由
func (s *HTTPServer) setupRoutes() {
	s.setupStaticRoutes()

	api := s.router.Group("/api/v1")

	s.setupHealthRoutes(api)
	s.setupNotifyRoutes(api)
	s.setupAdminRoutes(api)
	s.setupLogRoutes(api)
}

// setupStaticRoutes 设置静态文件路由 (前端资源)
func (s *HTTPServer) setupStaticRoutes() {
	staticDir := config.EnvCfg.STATIC_DIR

	if _, err := os.Stat(staticDir); os.IsNotExist(err) {
		logger.Warn(fmt.Sprintf("静态文件目录不存在，跳过前端资源服务: %s", staticDir))
		return
	}

	logger.Info(fmt.Sprintf("启用前端静态文件服务, dir=%s", staticDir))

	indexFile := filepath.Join(staticDir, "index.html")
	fs := gin.Dir(staticDir, false)
	fileServerStatic := http.StripPrefix("/", http.FileServer(fs))

	s.router.GET("/", func(c *gin.Context) {
		c.File(indexFile)
	})
	s.router.HEAD("/", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	s.router.NoRoute(func(c *gin.Context) {
		reqPath := c.Request.URL.Path

		if reqPath == "/api" || strings.HasPrefix(reqPath, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"error": "API endpoint not found"})
			return
		}

		file, err := fs.Open(reqPath)
		if err != nil {
			c.File(indexFile)
			return
		}
		stat, statErr := file.Stat()
		_ = file.Close()
		if statErr != nil || stat.IsDir() {
			c.File(indexFile)
			return
		}

		fileServerStatic.ServeHTTP(c.Writer, c.Request)
	})
}

// logSupportedApps 记录支持的应用端点
func (s *HTTPServer) logSupportedApps() {
	apps := s.configManager.GetNotificationApps()
	for _, appConfig := range apps {
		if !appConfig.Enabled {
			continue
		}

		authStatus := "无需认证"
		if appConfig.Auth != nil && appConfig.Auth.Enabled {
			authStatus = "需要Token认证"
		}
		logger.Info(fmt.Sprintf("支持应用端点: endpoint=/api/v1/notify/%s, app_name=%s, auth_status=%s", appConfig.AppID, appConfig.Name, authStatus))
	}
}

// Start 启动服务器
func (s *HTTPServer) Start() error {
	logger.Info(fmt.Sprintf("启动HTTP服务器, addr=%s", s.server.Addr))
	return s.server.ListenAndServe()
}

// Stop 停止服务器
func (s *HTTPServer) Stop(ctx context.Context) error {
	logger.Info("停止HTTP服务器")
	return s.server.Shutdown(ctx)
}
