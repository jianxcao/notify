package pluginmgr

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"plugin"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/jianxcao/notify/backend/pkg/logger"
	"github.com/jianxcao/notify/backend/pkg/pluginsdk"
)

// PluginConfig 插件配置结构
type PluginConfig struct {
	// 插件元信息
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Author      string `json:"author,omitempty"`

	// 插件设置
	Settings map[string]any `json:"settings,omitempty"`

	// UI配置
	UI *pluginsdk.UIConfig `json:"ui,omitempty"`

	// 插件状态
	Enabled    bool   `json:"enabled"`
	TestData   any    `json:"test_data,omitempty"`
	ConfigFile string `json:"-"` // setting.json 文件路径
}

// LoadedPlugin 已加载的插件实例
type LoadedPlugin struct {
	Config   *PluginConfig
	Instance pluginsdk.Plugin
	LoadedAt time.Time
}

// BuiltinPlugin 内置插件注册项
type BuiltinPlugin struct {
	Instance      pluginsdk.Plugin
	DefaultConfig []byte
}

// Manager 插件管理器（并发安全，支持内置插件 + 外部 .so 插件共存）
type Manager struct {
	mu sync.RWMutex
	// 插件根目录
	pluginsDir string
	// 内置插件注册表 map[pluginID]BuiltinPlugin
	builtins map[string]BuiltinPlugin
	// 已加载的插件 map[pluginID]*LoadedPlugin
	plugins map[string]*LoadedPlugin
}

// NewManager 创建插件管理器
func NewManager(pluginsDir string) *Manager {
	return &Manager{
		pluginsDir: pluginsDir,
		builtins:   make(map[string]BuiltinPlugin),
		plugins:    make(map[string]*LoadedPlugin),
	}
}

// RegisterBuiltin 注册内置插件（调用 LoadAll 时自动初始化并合并本地持久化配置）
func (m *Manager) RegisterBuiltin(bp BuiltinPlugin) error {
	if bp.Instance == nil || strings.TrimSpace(bp.Instance.ID()) == "" {
		return fmt.Errorf("内置插件实例或ID不能为空")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.builtins[bp.Instance.ID()] = bp
	return nil
}

func cloneSettingValue(v any) any {
	switch val := v.(type) {
	case map[string]any:
		return cloneSettings(val)
	case []any:
		cp := make([]any, len(val))
		for i, item := range val {
			cp[i] = cloneSettingValue(item)
		}
		return cp
	case []string:
		return append([]string(nil), val...)
	default:
		return v
	}
}

func cloneSettings(src map[string]any) map[string]any {
	if src == nil {
		return nil
	}
	dst := make(map[string]any, len(src))
	for k, v := range src {
		dst[k] = cloneSettingValue(v)
	}
	return dst
}

// isMuslSystem 检测当前系统是否使用 musl libc
func isMuslSystem() bool {
	muslPaths := []string{
		"/lib/ld-musl-x86_64.so.1",  // x86_64
		"/lib/ld-musl-aarch64.so.1", // arm64
		"/lib/ld-musl-i386.so.1",    // i386
		"/lib/ld-musl-armhf.so.1",   // armhf
	}

	for _, path := range muslPaths {
		if _, err := os.Stat(path); err == nil {
			return true
		}
	}

	if files, err := os.ReadDir("/lib"); err == nil {
		for _, file := range files {
			if strings.HasPrefix(file.Name(), "ld-musl-") {
				return true
			}
		}
	}

	if files, err := os.ReadDir("/usr/lib"); err == nil {
		for _, file := range files {
			if strings.HasPrefix(file.Name(), "ld-musl-") {
				return true
			}
		}
	}

	return false
}

// findPluginFile 根据当前系统查找合适的插件文件
func (m *Manager) findPluginFile(pluginDir string) (string, error) {
	isMusl := isMuslSystem()

	var possibleFiles []string
	if isMusl {
		possibleFiles = []string{
			fmt.Sprintf("plugin-%s-%s-musl.so", runtime.GOOS, runtime.GOARCH),
			fmt.Sprintf("plugin-%s-%s.so", runtime.GOOS, runtime.GOARCH),
			"plugin.so",
		}
	} else {
		possibleFiles = []string{
			fmt.Sprintf("plugin-%s-%s.so", runtime.GOOS, runtime.GOARCH),
			"plugin.so",
		}
	}

	for _, filename := range possibleFiles {
		fullPath := filepath.Join(pluginDir, filename)
		if _, err := os.Stat(fullPath); err == nil {
			pluginType := "glibc"
			if strings.Contains(filename, "-musl.so") {
				pluginType = "musl"
			} else if filename == "plugin.so" {
				pluginType = "通用"
			}

			logger.Info(fmt.Sprintf("[%s] 找到适用于系统 %s-%s (%s) 的插件文件",
				filepath.Base(pluginDir), runtime.GOOS, runtime.GOARCH, pluginType),
				"文件", filename, "路径", fullPath)
			return fullPath, nil
		}
	}

	libcType := "glibc"
	if isMusl {
		libcType = "musl"
	}
	return "", fmt.Errorf("未找到适用于系统 %s-%s (%s) 的插件文件", runtime.GOOS, runtime.GOARCH, libcType)
}

// LoadAll 加载所有内置插件及外部 .so 插件
func (m *Manager) LoadAll() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	newPlugins := make(map[string]*LoadedPlugin, len(m.builtins))
	loadCount := 0

	// 1. 先加载所有内置插件（自动复用老用户已有的本地 setting.json，且不依赖外部 .so）
	for id, bp := range m.builtins {
		loaded, err := m.buildBuiltinLocked(bp)
		if err != nil {
			logger.Error(fmt.Sprintf("加载内置插件失败 [%s]", id), "error", err)
			continue
		}
		newPlugins[id] = loaded
		loadCount++
		logger.Info(fmt.Sprintf("成功加载内置插件: %s", id))
	}

	// 2. 扫描外部插件目录加载自定义 .so 插件（若目录不存在则跳过，不影响已加载的内置插件）
	if _, err := os.Stat(m.pluginsDir); os.IsNotExist(err) {
		m.plugins = newPlugins
		logger.Info(fmt.Sprintf("外部插件目录不存在，仅启用内置插件: dir=%s, loaded=%d", m.pluginsDir, loadCount))
		return nil
	}

	entries, err := os.ReadDir(m.pluginsDir)
	if err != nil {
		m.plugins = newPlugins
		logger.Warn("读取外部插件目录失败，仅启用内置插件", "dir", m.pluginsDir, "error", err)
		return nil
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		pluginDir := filepath.Join(m.pluginsDir, entry.Name())
		if m.isBuiltinDirLocked(entry.Name(), pluginDir) {
			logger.Info(fmt.Sprintf("检测到内置插件同源目录，已复用本地配置并跳过外部 .so 加载: %s", entry.Name()))
			continue
		}

		loaded, err := m.buildExternalLocked(pluginDir)
		if err != nil {
			logger.Error(fmt.Sprintf("加载插件失败 [%s]", entry.Name()), "error", err)
			continue
		}

		newPlugins[loaded.Config.ID] = loaded
		loadCount++
		logger.Info(fmt.Sprintf("成功加载外部插件: %s", entry.Name()))
	}

	m.plugins = newPlugins
	logger.Info(fmt.Sprintf("插件加载完成，共加载 %d 个插件", loadCount))
	return nil
}

// resolveBuiltinConfigFileLocked 查找内置插件在本地磁盘上的 setting.json 路径（兼容老用户任意子目录名）
func (m *Manager) resolveBuiltinConfigFileLocked(pluginID string) string {
	if strings.TrimSpace(m.pluginsDir) == "" {
		return ""
	}
	standardPath := filepath.Join(m.pluginsDir, pluginID, "setting.json")
	if _, err := os.Stat(standardPath); err == nil {
		return standardPath
	}
	if entries, err := os.ReadDir(m.pluginsDir); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			candidate := filepath.Join(m.pluginsDir, entry.Name(), "setting.json")
			if data, rErr := os.ReadFile(candidate); rErr == nil {
				var meta struct {
					ID string `json:"id"`
				}
				if json.Unmarshal(data, &meta) == nil && meta.ID == pluginID {
					return candidate
				}
			}
		}
	}
	return standardPath
}

// isBuiltinDirLocked 判断外部目录是否属于已注册的内置插件（避免老用户残留旧版 .so 引发版本报错）
func (m *Manager) isBuiltinDirLocked(dirName, pluginDir string) bool {
	if _, ok := m.builtins[dirName]; ok {
		return true
	}
	if data, err := os.ReadFile(filepath.Join(pluginDir, "setting.json")); err == nil {
		var meta struct {
			ID string `json:"id"`
		}
		if json.Unmarshal(data, &meta) == nil {
			if _, ok := m.builtins[meta.ID]; ok {
				return true
			}
		}
	}
	return false
}

// buildBuiltinLocked 构建单个内置插件实例（调用方需持有 m.mu 写锁）
func (m *Manager) buildBuiltinLocked(bp BuiltinPlugin) (*LoadedPlugin, error) {
	var config PluginConfig
	if len(bp.DefaultConfig) > 0 {
		if err := json.Unmarshal(bp.DefaultConfig, &config); err != nil {
			return nil, fmt.Errorf("解析内置插件默认配置失败: %w", err)
		}
	}
	pluginID := bp.Instance.ID()
	if config.ID == "" {
		config.ID = pluginID
	}
	if config.ID != pluginID {
		return nil, fmt.Errorf("内置插件ID不匹配: 配置=%s, 实例=%s", config.ID, pluginID)
	}
	if config.Name == "" {
		config.Name = pluginID
	}

	finalSettings := make(map[string]any)
	if defaultSettings := bp.Instance.DefaultSettings(); defaultSettings != nil {
		for k, v := range defaultSettings {
			finalSettings[k] = cloneSettingValue(v)
		}
	}
	if config.Settings != nil {
		for k, v := range config.Settings {
			finalSettings[k] = cloneSettingValue(v)
		}
	}

	configFile := m.resolveBuiltinConfigFileLocked(pluginID)
	if configFile != "" {
		if diskData, err := os.ReadFile(configFile); err == nil {
			var diskCfg PluginConfig
			if uErr := json.Unmarshal(diskData, &diskCfg); uErr == nil {
				// 保留老用户的启用状态与全部自定义配置项
				config.Enabled = diskCfg.Enabled
				for k, v := range diskCfg.Settings {
					finalSettings[k] = cloneSettingValue(v)
				}
				if config.TestData == nil && diskCfg.TestData != nil {
					config.TestData = diskCfg.TestData
				}
			} else {
				logger.Warn("解析本地内置插件配置失败，将回退使用内置默认配置", "file", configFile, "error", uErr)
			}
		}
	}

	config.Settings = finalSettings
	config.ConfigFile = configFile

	return &LoadedPlugin{
		Config:   &config,
		Instance: bp.Instance,
		LoadedAt: time.Now(),
	}, nil
}

// buildExternalLocked 加载单个外部 .so 插件（调用方需持有 m.mu 写锁）
func (m *Manager) buildExternalLocked(pluginDir string) (*LoadedPlugin, error) {
	configFile := filepath.Join(pluginDir, "setting.json")
	configData, err := os.ReadFile(configFile)
	if err != nil {
		return nil, fmt.Errorf("读取插件配置文件失败: %w", err)
	}

	var config PluginConfig
	if err := json.Unmarshal(configData, &config); err != nil {
		return nil, fmt.Errorf("解析插件配置失败: %w", err)
	}

	if config.ID == "" {
		return nil, fmt.Errorf("插件ID不能为空")
	}
	if config.Name == "" {
		return nil, fmt.Errorf("插件名称不能为空")
	}
	config.ConfigFile = configFile

	soFile, err := m.findPluginFile(pluginDir)
	if err != nil {
		return nil, fmt.Errorf("查找插件文件失败: %w", err)
	}

	p, err := plugin.Open(soFile)
	if err != nil {
		return nil, fmt.Errorf("打开插件文件失败: %w", err)
	}

	sym, err := p.Lookup("NewPlugin")
	if err != nil {
		return nil, fmt.Errorf("插件构造函数 NewPlugin 不存在: %w", err)
	}

	funcValue := reflect.ValueOf(sym)
	funcType := funcValue.Type()

	if funcType.NumIn() != 0 || funcType.NumOut() != 2 {
		return nil, fmt.Errorf("插件构造函数签名错误")
	}

	results := funcValue.Call([]reflect.Value{})

	if !results[1].IsNil() {
		err := results[1].Interface().(error)
		return nil, fmt.Errorf("创建插件实例失败: %w", err)
	}

	instanceInterface := results[0].Interface()
	instance, err := pluginsdk.WrapPlugin(instanceInterface)
	if err != nil {
		return nil, fmt.Errorf("插件实例类型错误，期望 pluginsdk.Plugin，实际 %T", instanceInterface)
	}

	if instance.ID() != config.ID {
		return nil, fmt.Errorf("插件ID不匹配: 配置=%s, 实例=%s", config.ID, instance.ID())
	}

	finalSettings := make(map[string]any)
	if defaultSettings := instance.DefaultSettings(); defaultSettings != nil {
		for k, v := range defaultSettings {
			finalSettings[k] = cloneSettingValue(v)
		}
	}
	if config.Settings != nil {
		for k, v := range config.Settings {
			finalSettings[k] = cloneSettingValue(v)
		}
	}

	config.Settings = finalSettings

	return &LoadedPlugin{
		Config:   &config,
		Instance: instance,
		LoadedAt: time.Now(),
	}, nil
}

// GetPlugin 获取插件实例
func (m *Manager) GetPlugin(pluginID string) (*LoadedPlugin, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	p, exists := m.plugins[pluginID]
	if !exists {
		return nil, false
	}
	cfgCopy := *p.Config
	cfgCopy.Settings = cloneSettings(p.Config.Settings)
	return &LoadedPlugin{
		Config:   &cfgCopy,
		Instance: p.Instance,
		LoadedAt: p.LoadedAt,
	}, true
}

// GetAllPlugins 获取所有已加载的插件副本
func (m *Manager) GetAllPlugins() map[string]*LoadedPlugin {
	m.mu.RLock()
	defer m.mu.RUnlock()

	res := make(map[string]*LoadedPlugin, len(m.plugins))
	for k, p := range m.plugins {
		cfgCopy := *p.Config
		cfgCopy.Settings = cloneSettings(p.Config.Settings)
		res[k] = &LoadedPlugin{
			Config:   &cfgCopy,
			Instance: p.Instance,
			LoadedAt: p.LoadedAt,
		}
	}
	return res
}

// ProcessChain 处理插件链（锁外执行插件逻辑，避免阻塞并发请求）
func (m *Manager) ProcessChain(ctx context.Context, pluginID string, input map[string]any) (*pluginsdk.Output, error) {
	m.mu.RLock()
	loadedPlugin, exists := m.plugins[pluginID]
	if !exists {
		m.mu.RUnlock()
		return nil, fmt.Errorf("插件不存在: %s", pluginID)
	}
	enabled := loadedPlugin.Config.Enabled
	instance := loadedPlugin.Instance
	settingsSnapshot := cloneSettings(loadedPlugin.Config.Settings)
	m.mu.RUnlock()

	if !enabled {
		return nil, fmt.Errorf("插件未启用: %s", pluginID)
	}

	output, err := instance.Process(ctx, input, settingsSnapshot)
	if err != nil {
		return nil, fmt.Errorf("插件处理失败 [%s]: %w", pluginID, err)
	}
	if output == nil {
		return &pluginsdk.Output{IsNotify: false}, nil
	}

	if output.Meta == nil {
		output.Meta = &pluginsdk.MetaData{}
	}
	output.Meta.PluginID = pluginID
	output.Meta.Req = input
	output.Meta.ProcessedAt = time.Now().Format(time.RFC3339)

	return output, nil
}

// UpdatePluginConfig 更新插件配置文件
func (m *Manager) UpdatePluginConfig(pluginID string, updates map[string]any) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	loadedPlugin, exists := m.plugins[pluginID]
	if !exists {
		return fmt.Errorf("插件不存在: %s", pluginID)
	}

	var config *PluginConfig
	if diskCfg, err := m.loadPluginConfig(loadedPlugin.Config.ConfigFile); err == nil {
		config = diskCfg
		if _, isBuiltin := m.builtins[pluginID]; isBuiltin {
			config.Name = loadedPlugin.Config.Name
			config.Version = loadedPlugin.Config.Version
			config.Description = loadedPlugin.Config.Description
			config.Author = loadedPlugin.Config.Author
			config.UI = loadedPlugin.Config.UI
			config.TestData = loadedPlugin.Config.TestData
		}
	} else if os.IsNotExist(err) || strings.TrimSpace(loadedPlugin.Config.ConfigFile) == "" {
		cfgCopy := *loadedPlugin.Config
		cfgCopy.Settings = cloneSettings(loadedPlugin.Config.Settings)
		config = &cfgCopy
	} else {
		return fmt.Errorf("读取插件配置失败: %w", err)
	}

	if settings, ok := updates["settings"].(map[string]any); ok {
		config.Settings = cloneSettings(settings)
	}
	if enabled, ok := updates["enabled"].(bool); ok {
		config.Enabled = enabled
	}

	if err := m.savePluginConfig(loadedPlugin.Config.ConfigFile, config); err != nil {
		return err
	}

	finalSettings := make(map[string]any)
	if defaultSettings := loadedPlugin.Instance.DefaultSettings(); defaultSettings != nil {
		for k, v := range defaultSettings {
			finalSettings[k] = cloneSettingValue(v)
		}
	}
	if config.Settings != nil {
		for k, v := range config.Settings {
			finalSettings[k] = cloneSettingValue(v)
		}
	}

	loadedPlugin.Config.Enabled = config.Enabled
	loadedPlugin.Config.Settings = finalSettings

	return nil
}

func (m *Manager) loadPluginConfig(configFile string) (*PluginConfig, error) {
	if strings.TrimSpace(configFile) == "" {
		return nil, os.ErrNotExist
	}
	data, err := os.ReadFile(configFile)
	if err != nil {
		return nil, err
	}

	var config PluginConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func (m *Manager) savePluginConfig(configFile string, config *PluginConfig) error {
	if strings.TrimSpace(configFile) == "" {
		return nil
	}
	dir := filepath.Dir(configFile)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建插件配置目录失败: %w", err)
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}

	perm := os.FileMode(0644)
	if info, sErr := os.Stat(configFile); sErr == nil {
		perm = info.Mode().Perm()
	}

	if tmpFile, tErr := os.CreateTemp(dir, ".setting-*.json.tmp"); tErr == nil {
		tmpName := tmpFile.Name()
		if _, wErr := tmpFile.Write(data); wErr == nil {
			_ = tmpFile.Chmod(perm)
			if cErr := tmpFile.Close(); cErr == nil {
				if rErr := os.Rename(tmpName, configFile); rErr == nil {
					return nil
				}
			}
		} else {
			_ = tmpFile.Close()
		}
		_ = os.Remove(tmpName)
	}

	if err := os.WriteFile(configFile, data, perm); err != nil {
		return fmt.Errorf("写入插件配置文件失败: %w", err)
	}
	return nil
}

// IsPluginEnabled 检查插件是否启用
func (m *Manager) IsPluginEnabled(pluginID string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if loadedPlugin, exists := m.plugins[pluginID]; exists {
		return loadedPlugin.Config.Enabled
	}
	return false
}

// GetPluginList 获取插件列表（用于API返回）
func (m *Manager) GetPluginList() []PluginInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()

	list := make([]PluginInfo, 0, len(m.plugins))
	for _, loadedPlugin := range m.plugins {
		info := PluginInfo{
			ID:          loadedPlugin.Config.ID,
			Name:        loadedPlugin.Config.Name,
			Version:     loadedPlugin.Config.Version,
			Description: loadedPlugin.Config.Description,
			Author:      loadedPlugin.Config.Author,
			Enabled:     loadedPlugin.Config.Enabled,
			LoadedAt:    loadedPlugin.LoadedAt.UnixMilli(),
			UI:          loadedPlugin.Config.UI,
			Settings:    cloneSettings(loadedPlugin.Config.Settings),
			TestData:    loadedPlugin.Config.TestData,
		}
		list = append(list, info)
	}

	sort.Slice(list, func(i, j int) bool {
		return list[i].Name < list[j].Name
	})

	return list
}

// PluginInfo 插件信息结构（用于API返回）
type PluginInfo struct {
	ID          string              `json:"id"`
	Name        string              `json:"name"`
	Version     string              `json:"version"`
	Description string              `json:"description"`
	Author      string              `json:"author,omitempty"`
	Enabled     bool                `json:"enabled"`
	LoadedAt    int64               `json:"loadedAt"`
	UI          *pluginsdk.UIConfig `json:"ui"`
	Settings    map[string]any      `json:"settings"`
	TestData    any                 `json:"test_data"`
}
