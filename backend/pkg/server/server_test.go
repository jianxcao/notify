package server

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/jianxcao/notify/backend/pkg/app"
	"github.com/jianxcao/notify/backend/pkg/config"
	"github.com/jianxcao/notify/backend/pkg/logger"
)

func setupTestServer(t *testing.T, initialYAML string) (*HTTPServer, string) {
	t.Helper()
	logger.Init()

	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte(initialYAML), 0644); err != nil {
		t.Fatalf("write temp config: %v", err)
	}

	cm := config.NewConfigManager(cfgPath)
	if _, err := cm.Load(); err != nil {
		t.Fatalf("load config: %v", err)
	}

	notifyApp := app.NewNotificationApp(cm)
	srv := NewHTTPServer(notifyApp, ":0", cm, cfgPath)
	return srv, cfgPath
}

func TestAuthAndQueryTokenAndMultipart(t *testing.T) {
	origUser := config.EnvCfg.NOTIFY_USERNAME
	origPass := config.EnvCfg.NOTIFY_PASSWORD
	config.EnvCfg.NOTIFY_USERNAME = "admin"
	config.EnvCfg.NOTIFY_PASSWORD = "s3cr3t!"
	defer func() {
		config.EnvCfg.NOTIFY_USERNAME = origUser
		config.EnvCfg.NOTIFY_PASSWORD = origPass
	}()

	yamlCfg := `
notifiers: {}
templates:
  tpl1:
    id: tpl1
    name: TestTpl
    title: "{{.level | upper}}: {{.title}}"
    content: "{{.content}}"
notification_apps:
  custom_map_key:
    app_id: alert_app
    name: AlertApp
    enabled: true
    notifiers: []
    template_id: tpl1
    auth:
      enabled: true
      token: app_secret_token
`
	srv, _ := setupTestServer(t, yamlCfg)

	// 1. 未认证访问 /api/v1/logs/stream 应被拒绝 (401)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/logs/stream", nil)
	w := httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated /logs/stream, got %d", w.Code)
	}

	// 2. 应用接口未带 Token 应返回 403
	req = httptest.NewRequest(http.MethodGet, "/api/v1/notify/alert_app?title=hi&content=body", nil)
	w = httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without app token, got %d", w.Code)
	}

	// 3. 应用接口使用 URL ?token=app_secret_token 应通过认证（因未配置 notifier 返回业务码 5001 而非 403）
	req = httptest.NewRequest(http.MethodGet, "/api/v1/notify/alert_app?token=app_secret_token&title=hi&content=body&level=warn", nil)
	w = httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid query token, got %d", w.Code)
	}
	var res BaseRes
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if res.Code != NOTIFICATION_SEND_FAILED {
		t.Fatalf("expected business code %d (passed auth, no notifier), got %d (%s)", NOTIFICATION_SEND_FAILED, res.Code, res.Msg)
	}

	// 4. multipart/form-data 请求应正常解析，不会因提前读取 Body 导致 EOF，且能合并查询参数
	var bodyBuf bytes.Buffer
	mw := multipart.NewWriter(&bodyBuf)
	_ = mw.WriteField("data", `{"title":"emby","content":"playing"}`)
	_ = mw.Close()

	req = httptest.NewRequest(http.MethodPost, "/api/v1/notify/alert_app?level=info", &bodyBuf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer app_secret_token")
	w = httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for multipart request, got %d: %s", w.Code, w.Body.String())
	}

	// 5. 管理接口 Basic Auth 校验
	basic := base64.StdEncoding.EncodeToString([]byte("admin:s3cr3t!"))
	req = httptest.NewRequest(http.MethodGet, "/api/v1/admin/apps", nil)
	req.Header.Set("Authorization", "Basic "+basic)
	w = httptest.NewRecorder()
	srv.router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for authenticated /admin/apps, got %d", w.Code)
	}
}

func TestConcurrentConfigReadAndWrite(t *testing.T) {
	origUser := config.EnvCfg.NOTIFY_USERNAME
	origPass := config.EnvCfg.NOTIFY_PASSWORD
	config.EnvCfg.NOTIFY_USERNAME = ""
	config.EnvCfg.NOTIFY_PASSWORD = ""
	defer func() {
		config.EnvCfg.NOTIFY_USERNAME = origUser
		config.EnvCfg.NOTIFY_PASSWORD = origPass
	}()

	srv, _ := setupTestServer(t, "notifiers: {}\ntemplates: {}\nnotification_apps: {}\n")

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(2)
		go func(idx int) {
			defer wg.Done()
			payload := `{"id":"t1","name":"T1","title":"{{.title}}","content":"{{.content}}"}`
			req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/templates", bytes.NewBufferString(payload))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			srv.router.ServeHTTP(w, req)

			req2 := httptest.NewRequest(http.MethodPut, "/api/v1/admin/templates/t1", bytes.NewBufferString(payload))
			req2.Header.Set("Content-Type", "application/json")
			w2 := httptest.NewRecorder()
			srv.router.ServeHTTP(w2, req2)
		}(i)

		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
				w := httptest.NewRecorder()
				srv.router.ServeHTTP(w, req)
			}
		}()
	}
	wg.Wait()
}
