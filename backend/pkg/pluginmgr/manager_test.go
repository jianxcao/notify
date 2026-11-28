package pluginmgr_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/jianxcao/notify/backend/pkg/builtinplugins/emby"
	"github.com/jianxcao/notify/backend/pkg/logger"
	"github.com/jianxcao/notify/backend/pkg/pluginmgr"
)

type errRoundTripper struct{}

func (errRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("mock offline")
}

func init() {
	logger.Init()
}

func TestBuiltinEmbyFreshInstallAndSaveConfig(t *testing.T) {
	// 1. 全新安装场景：连 plugins 目录都不存在时，内置 emby 仍应自动可用且支持首次落盘保存
	nonExistentPluginsDir := filepath.Join(t.TempDir(), "plugins")
	mgr := pluginmgr.NewManager(nonExistentPluginsDir)
	if err := mgr.RegisterBuiltin(pluginmgr.BuiltinPlugin{
		Instance:      &emby.EmbyPlugin{},
		DefaultConfig: emby.DefaultConfigJSON(),
	}); err != nil {
		t.Fatalf("RegisterBuiltin failed: %v", err)
	}
	if err := mgr.LoadAll(); err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}

	if !mgr.IsPluginEnabled("emby") {
		t.Fatalf("expected builtin emby enabled by default")
	}
	p, ok := mgr.GetPlugin("emby")
	if !ok || p.Config.UI == nil {
		t.Fatalf("expected builtin emby loaded with UI config")
	}

	// 用户在 Web 界面首次修改设置并禁用再启用，应自动创建 /config/plugins/emby/setting.json
	if err := mgr.UpdatePluginConfig("emby", map[string]any{
		"settings": map[string]any{
			"emby_base_url": "https://my-emby.example.com:8096",
			"emby_api_key":  "user_secret_key",
			"targets":       "userA,userB",
		},
	}); err != nil {
		t.Fatalf("UpdatePluginConfig on fresh install failed: %v", err)
	}

	savedPath := filepath.Join(nonExistentPluginsDir, "emby", "setting.json")
	if _, err := os.Stat(savedPath); err != nil {
		t.Fatalf("expected setting.json created at %s: %v", savedPath, err)
	}
}

func TestExistingUserUpgradeWithStaleSOAndCustomSettings(t *testing.T) {
	// 2. 老用户升级场景：/config/plugins/emby/ 下存在用户的 setting.json 以及旧版不兼容的 .so 文件
	pluginsDir := t.TempDir()
	embyDir := filepath.Join(pluginsDir, "emby")
	if err := os.MkdirAll(embyDir, 0755); err != nil {
		t.Fatalf("mkdir emby: %v", err)
	}

	// 写入一个非法的旧 .so 文件（若尝试 plugin.Open 必定报错失败）
	if err := os.WriteFile(filepath.Join(embyDir, "plugin.so"), []byte("corrupted-old-go-1.25-so-binary"), 0644); err != nil {
		t.Fatalf("write fake plugin.so: %v", err)
	}

	// 写入老用户已保存的自定义配置（如禁用或自定义 API Key / 过滤用户）
	legacyCfg := map[string]any{
		"id":      "emby",
		"name":    "Emby插件",
		"version": "0.9.0",
		"enabled": true,
		"settings": map[string]any{
			"emby_base_url":     "https://legacy-emby.local:8920",
			"emby_api_key":      "legacy_api_key_999",
			"notify_emby_users": "alice",
			"link_source":       "emby",
		},
	}
	legacyBytes, _ := json.MarshalIndent(legacyCfg, "", "  ")
	if err := os.WriteFile(filepath.Join(embyDir, "setting.json"), legacyBytes, 0600); err != nil {
		t.Fatalf("write legacy setting.json: %v", err)
	}

	mgr := pluginmgr.NewManager(pluginsDir)
	_ = mgr.RegisterBuiltin(pluginmgr.BuiltinPlugin{
		Instance:      &emby.EmbyPlugin{},
		DefaultConfig: emby.DefaultConfigJSON(),
	})
	if err := mgr.LoadAll(); err != nil {
		t.Fatalf("LoadAll failed on upgrade: %v", err)
	}

	loaded, exists := mgr.GetPlugin("emby")
	if !exists {
		t.Fatalf("expected emby plugin loaded")
	}
	if loaded.Config.Settings["emby_base_url"] != "https://legacy-emby.local:8920" ||
		loaded.Config.Settings["emby_api_key"] != "legacy_api_key_999" ||
		loaded.Config.Settings["notify_emby_users"] != "alice" {
		t.Fatalf("expected legacy settings preserved, got: %+v", loaded.Config.Settings)
	}
	// 新版默认项（如 is_show_season）应自动补齐，且 UI Schema 应自动升级为最新内置版本
	if loaded.Config.Settings["is_show_season"] != true {
		t.Fatalf("expected new default setting is_show_season=true merged, got: %v", loaded.Config.Settings["is_show_season"])
	}
	if loaded.Config.UI == nil || loaded.Config.Version != "1.0.0" {
		t.Fatalf("expected builtin UI and version upgraded, got version=%s, ui=%v", loaded.Config.Version, loaded.Config.UI)
	}

	// 验证处理真实事件正常运作（使用离线 Mock Transport 避免真实 DNS 查询耗时）
	origClient := emby.EmbyHTTPClient
	emby.EmbyHTTPClient = &http.Client{Transport: errRoundTripper{}}
	defer func() { emby.EmbyHTTPClient = origClient }()

	out, err := mgr.ProcessChain(context.Background(), "emby", map[string]any{
		"Event": "playback.start",
		"User":  map[string]any{"Name": "alice"},
		"Item":  map[string]any{"Id": "42", "Type": "Movie", "Name": "Interstellar", "ProductionYear": 2014},
	})
	if err != nil || !out.IsNotify || out.URL != "https://legacy-emby.local:8920/web/index.html#!/item?id=42" {
		t.Fatalf("unexpected ProcessChain result: err=%v, out=%+v", err, out)
	}
}

func TestExistingUserCustomSubfolderAndDisabledStatePreserved(t *testing.T) {
	// 3. 老用户将解压后的插件目录命名为非标准名（如 emby-v1），且手动将其设为了禁用状态 (enabled: false)
	pluginsDir := t.TempDir()
	customDir := filepath.Join(pluginsDir, "emby-v1")
	if err := os.MkdirAll(customDir, 0755); err != nil {
		t.Fatalf("mkdir customDir: %v", err)
	}
	_ = os.WriteFile(filepath.Join(customDir, "plugin.so"), []byte("invalid-so"), 0644)
	_ = os.WriteFile(filepath.Join(customDir, "setting.json"), []byte(`{"id":"emby","name":"Emby","enabled":false,"settings":{"targets":"t1"}}`), 0644)

	mgr := pluginmgr.NewManager(pluginsDir)
	_ = mgr.RegisterBuiltin(pluginmgr.BuiltinPlugin{
		Instance:      &emby.EmbyPlugin{},
		DefaultConfig: emby.DefaultConfigJSON(),
	})
	if err := mgr.LoadAll(); err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}

	if mgr.IsPluginEnabled("emby") {
		t.Fatalf("expected disabled state from user setting.json preserved")
	}
	loaded, ok := mgr.GetPlugin("emby")
	if !ok || loaded.Config.Settings["targets"] != "t1" {
		t.Fatalf("expected settings from custom subfolder preserved, got: %+v", loaded)
	}
}

func TestBuiltinEmbyAndExternalDemoPluginCoexistence(t *testing.T) {
	// 4. 验证内置 emby 与外部真实编译的 demo .so 插件可同时加载并独立运行
	pluginsDir := t.TempDir()
	demoDir := filepath.Join(pluginsDir, "demo")
	if err := os.MkdirAll(demoDir, 0755); err != nil {
		t.Fatalf("mkdir demo: %v", err)
	}

	soPath := filepath.Join(demoDir, "plugin.so")
	buildArgs := []string{"build", "-buildmode=plugin"}
	if raceEnabled {
		buildArgs = append(buildArgs, "-race")
	} else {
		buildArgs = append(buildArgs, "-ldflags=-s -w")
	}
	buildArgs = append(buildArgs, "-o", soPath, ".")
	cmd := exec.Command("go", buildArgs...)
	cmd.Dir = filepath.Clean("../../plugins/demo")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build demo plugin.so failed: %v\n%s", err, string(out))
	}

	demoSetting := `{"id":"demo","name":"Demo Plugin","version":"1.0.0","description":"demo","enabled":true,"settings":{"prefix":"CustomPrefix"}}`
	if err := os.WriteFile(filepath.Join(demoDir, "setting.json"), []byte(demoSetting), 0644); err != nil {
		t.Fatalf("write demo setting.json: %v", err)
	}

	mgr := pluginmgr.NewManager(pluginsDir)
	_ = mgr.RegisterBuiltin(pluginmgr.BuiltinPlugin{
		Instance:      &emby.EmbyPlugin{},
		DefaultConfig: emby.DefaultConfigJSON(),
	})
	if err := mgr.LoadAll(); err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}

	if !mgr.IsPluginEnabled("emby") || !mgr.IsPluginEnabled("demo") {
		t.Fatalf("expected both builtin emby and external demo enabled")
	}

	demoOut, err := mgr.ProcessChain(context.Background(), "demo", map[string]any{
		"title":   "Hello",
		"content": "World",
		"targets": " u1 , u2 ",
	})
	if err != nil || !demoOut.IsNotify || demoOut.Title != "CustomPrefix: Hello" || len(demoOut.Targets) != 2 {
		t.Fatalf("unexpected demo plugin output: err=%v, out=%+v", err, demoOut)
	}
}

