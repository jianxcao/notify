package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/jianxcao/notify/backend/pkg/config"
	"github.com/jianxcao/notify/backend/pkg/logger"
)

func init() {
	logger.Init()
}

func TestTemplateFunctionsAndCacheInvalidation(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.yaml")
	yamlContent := `
notifiers: {}
templates:
  t1:
    id: t1
    name: T1
    title: "{{.level | upper}} - {{.sub | lower}} - {{.raw | trim}}"
    content: "{{printf \"%.1f\" (mul (div .pos .total) 100)}}%"
notification_apps: {}
`
	if err := os.WriteFile(cfgPath, []byte(yamlContent), 0644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cm := config.NewConfigManager(cfgPath)
	if _, err := cm.Load(); err != nil {
		t.Fatalf("load config: %v", err)
	}

	na := NewNotificationApp(cm)

	data := map[string]any{
		"level": "warn",
		"sub":   "TEST",
		"raw":   "  hello  ",
		"pos":   "25",  // 字符串形式（模拟 GET query 参数）
		"total": "100", // 字符串形式
	}

	tmpl, err := na.getTemplateContent("t1")
	if err != nil {
		t.Fatalf("getTemplateContent: %v", err)
	}

	title, err := na.renderTemplate("t1_title", tmpl.Title, &data)
	if err != nil || title != "WARN - test - hello" {
		t.Fatalf("unexpected title: %q, err=%v", title, err)
	}

	content, err := na.renderTemplate("t1_content", tmpl.Content, &data)
	if err != nil || content != "25.0%" {
		t.Fatalf("unexpected content: %q, err=%v", content, err)
	}

	na.InvalidateTemplateCache()

	// 验证 targets 支持逗号字符串与 JSON 数组渲染结果（兼容 README 文档示例）
	arrayData := map[string]any{
		"targets": []any{"ou_1", "4d7a3c6g", "user@example.com"},
	}
	renderedTargets, err := na.renderTemplate("targets_test", "{{.targets}}", &arrayData)
	if err != nil {
		t.Fatalf("render targets failed: %v", err)
	}
	parsed := parseRenderedTargets(renderedTargets)
	if len(parsed) != 3 || parsed[0] != "ou_1" || parsed[1] != "4d7a3c6g" || parsed[2] != "user@example.com" {
		t.Fatalf("unexpected parsed targets from array: %v", parsed)
	}
}

func TestDisableNotifierRemovesFromActiveMap(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.yaml")
	yamlContent := `
notifiers:
  bot1:
    type: wechatWorkWebhookBot
    enabled: true
    key: test_key
templates:
  t1:
    id: t1
    name: T1
    title: "{{.title}}"
    content: "{{.content}}"
notification_apps:
  app1:
    app_id: app1
    name: App1
    enabled: true
    notifiers: ["bot1"]
    template_id: t1
`
	if err := os.WriteFile(cfgPath, []byte(yamlContent), 0644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cm := config.NewConfigManager(cfgPath)
	_, _ = cm.Load()
	na := NewNotificationApp(cm)

	if len(na.GetNotifiers()) != 1 {
		t.Fatalf("expected 1 active notifier, got %d", len(na.GetNotifiers()))
	}

	// 禁用 bot1 并重新初始化通知服务
	_ = cm.UpsertNotifier("bot1", config.NotifierInstance{
		Type:    config.WechatWorkWebhookBot,
		Enabled: false,
		Config:  map[string]any{"key": "test_key"},
	})
	na.InitNotifiers()

	if len(na.GetNotifiers()) != 0 {
		t.Fatalf("expected 0 active notifiers after disable, got %d", len(na.GetNotifiers()))
	}

	req := map[string]any{"title": "hi", "content": "msg"}
	if err := na.Send(context.Background(), config.NotificationApp{AppID: "app1"}, &req); err == nil {
		t.Fatalf("expected Send to fail when notifier is disabled")
	}
}
