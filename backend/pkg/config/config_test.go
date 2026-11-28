package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNotifierInlineYAMLSanitizationAndAppLookup(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.yaml")
	initial := "notifiers: {}\ntemplates: {}\nnotification_apps:\n  legacy_key:\n    app_id: real_app_id\n    name: LegacyApp\n    enabled: true\n"
	if err := os.WriteFile(cfgPath, []byte(initial), 0644); err != nil {
		t.Fatalf("write initial config: %v", err)
	}

	cm := NewConfigManager(cfgPath)
	if _, err := cm.Load(); err != nil {
		t.Fatalf("load config: %v", err)
	}

	// 验证 YAML key 与 app_id 不一致时仍能正常查找
	appCfg, mapKey, ok := cm.GetAppByID("real_app_id")
	if !ok || mapKey != "legacy_key" || appCfg.Name != "LegacyApp" {
		t.Fatalf("unexpected GetAppByID result: ok=%v, key=%s, app=%+v", ok, mapKey, appCfg)
	}

	// 验证重复 AppID 创建会被拦截
	if err := cm.CreateApp("another_key", NotificationApp{AppID: "real_app_id", Name: "Dup"}); err == nil {
		t.Fatalf("expected error creating duplicate AppID")
	}

	// 验证 Config 内含 type/enabled 时不会触发 yaml:",inline" 重复键序列化失败
	err := cm.UpsertNotifier("tg1", NotifierInstance{
		Type:    TelegramAppBot,
		Enabled: true,
		Config: map[string]interface{}{
			"type":      "telegramAppBot",
			"enabled":   false,
			"bot_token": "123:abc",
			"chat_id":   "-1001",
		},
	})
	if err != nil {
		t.Fatalf("UpsertNotifier failed: %v", err)
	}

	// 重新加载验证落盘文件合法且未污染外层 Enabled
	cm2 := NewConfigManager(cfgPath)
	if _, err := cm2.Load(); err != nil {
		t.Fatalf("reload config failed: %v", err)
	}
	inst, exists := cm2.GetNotifier("tg1")
	if !exists || !inst.Enabled || inst.Config["bot_token"] != "123:abc" {
		t.Fatalf("unexpected reloaded notifier: exists=%v, inst=%+v", exists, inst)
	}

	// 验证更新时若传入脱敏占位符 "***" 会保留原密钥
	if err := cm2.UpsertNotifier("tg1", NotifierInstance{
		Type:    TelegramAppBot,
		Enabled: true,
		Config: map[string]interface{}{
			"bot_token": "***",
			"chat_id":   "-2002",
		},
	}); err != nil {
		t.Fatalf("UpsertNotifier with masked token failed: %v", err)
	}
	instAfterMask, _ := cm2.GetNotifier("tg1")
	if instAfterMask.Config["bot_token"] != "123:abc" || instAfterMask.Config["chat_id"] != "-2002" {
		t.Fatalf("expected original bot_token preserved, got: %+v", instAfterMask.Config)
	}
}

func TestUninitializedConfigGettersAndPermissions(t *testing.T) {
	// 未调用 Load() 时各 Getter 不应 panic
	uninit := NewConfigManager("/nonexistent/config.yaml")
	if len(uninit.GetNotifiers()) != 0 || len(uninit.GetTemplates()) != 0 || len(uninit.GetNotificationApps()) != 0 {
		t.Fatalf("expected empty maps on uninitialized ConfigManager")
	}

	// 验证 SaveConfig 保留原文件权限 (0600) 及软链接目标
	tmpDir := t.TempDir()
	realPath := filepath.Join(tmpDir, "real_config.yaml")
	if err := os.WriteFile(realPath, []byte("notifiers: {}\ntemplates: {}\nnotification_apps: {}\n"), 0600); err != nil {
		t.Fatalf("write real config: %v", err)
	}
	linkPath := filepath.Join(tmpDir, "config_link.yaml")
	if err := os.Symlink(realPath, linkPath); err != nil {
		t.Fatalf("create symlink: %v", err)
	}

	cm := NewConfigManager(linkPath)
	if _, err := cm.Load(); err != nil {
		t.Fatalf("load via symlink: %v", err)
	}
	if err := cm.CreateTemplate("t1", MessageTemplate{ID: "t1", Name: "T1", Title: "hi"}); err != nil {
		t.Fatalf("CreateTemplate via symlink: %v", err)
	}

	linfo, err := os.Lstat(linkPath)
	if err != nil || linfo.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("expected symlink to be preserved, mode=%v, err=%v", linfo.Mode(), err)
	}
	rinfo, err := os.Stat(realPath)
	if err != nil || rinfo.Mode().Perm() != 0600 {
		t.Fatalf("expected file mode 0600 preserved, got %o (err=%v)", rinfo.Mode().Perm(), err)
	}
}
