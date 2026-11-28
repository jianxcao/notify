package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"gopkg.in/yaml.v3"
)

type NotifiersType string

var (
	WechatWorkAPPBot     NotifiersType = "wechatWorkAPPBot"
	WechatWorkWebhookBot NotifiersType = "wechatWorkWebhookBot"
	TelegramAppBot       NotifiersType = "telegramAppBot"
	DingTalkAppBot       NotifiersType = "dingTalkAppBot"
	FeishuAppBot         NotifiersType = "feishuAppBot"
)

// LoggerConfig 日志配置
type LoggerConfig struct {
	Level  string `yaml:"level" json:"level"`   // debug, info, warn, error
	Format string `yaml:"format" json:"format"` // json, text
}

// Config 主配置结构
type Config struct {
	Logger           *LoggerConfig               `yaml:"logger,omitempty" json:"logger,omitempty"`
	Notifiers        map[string]NotifierInstance `yaml:"notifiers" json:"notifiers"`
	Templates        map[string]MessageTemplate  `yaml:"templates" json:"templates"` // 消息模板配置
	NotificationApps map[string]NotificationApp  `yaml:"notification_apps" json:"notificationApps"`
}

// NotifierInstance 通知服务实例配置
type NotifierInstance struct {
	Type    NotifiersType          `yaml:"type" json:"type" binding:"required"`
	Enabled bool                   `yaml:"enabled" json:"enabled"`
	Config  map[string]interface{} `yaml:",inline" json:"config"`
}

// WechatWorkConfig 企业微信应用配置
type WechatWorkConfig struct {
	Enabled bool   `yaml:"enabled" json:"enabled"`
	CorpID  string `yaml:"corp_id" json:"corpId"`
	AgentID string `yaml:"agent_id" json:"agentId"`
	Secret  string `yaml:"secret" json:"secret"`
	Targets string `yaml:"targets" json:"targets"`
	Proxy   string `yaml:"proxy" json:"proxy"` // 代理服务器地址，格式: http://proxy.example.com:8080
}

// WechatWorkWebhookConfig 企业微信群机器人配置
type WechatWorkWebhookConfig struct {
	Enabled bool   `yaml:"enabled" json:"enabled"`
	Key     string `yaml:"key" json:"key"`     // 群机器人的 key
	Proxy   string `yaml:"proxy" json:"proxy"` // 代理服务器地址，格式: http://proxy.example.com:8080
}

// TelegramConfig Telegram配置
type TelegramConfig struct {
	Enabled  bool   `yaml:"enabled" json:"enabled"`
	BotToken string `yaml:"bot_token" json:"botToken"`
	ChatID   string `yaml:"chat_id" json:"chatId"` // 新增chatId字段
	Proxy    string `yaml:"proxy" json:"proxy"`    // 代理服务器地址，格式: http://proxy.example.com:8080
}

// DingTalkConfig 钉钉配置
type DingTalkConfig struct {
	Enabled     bool   `yaml:"enabled" json:"enabled"`
	AccessToken string `yaml:"access_token" json:"accessToken"`
	Secret      string `yaml:"secret" json:"secret"`
	Targets     string `yaml:"targets" json:"targets"`
	Proxy       string `yaml:"proxy" json:"proxy"` // 代理服务器地址，格式: http://proxy.example.com:8080
}

// FeishuConfig 飞书配置
type FeishuConfig struct {
	Enabled   bool   `yaml:"enabled" json:"enabled"`
	AppID     string `yaml:"app_id" json:"appId"`         // 飞书应用ID
	AppSecret string `yaml:"app_secret" json:"appSecret"` // 飞书应用密钥
	Targets   string `yaml:"targets" json:"targets"`       // 默认发送目标(用户ID或群ID)
	Proxy     string `yaml:"proxy" json:"proxy"`           // 代理服务器地址，格式: http://proxy.example.com:8080
}

// NotificationApp 通知应用配置
type NotificationApp struct {
	AppID        string   `yaml:"app_id" json:"appId" binding:"required"`
	Name         string   `yaml:"name" json:"name"`
	Description  string   `yaml:"description" json:"description"`
	Enabled      bool     `yaml:"enabled" json:"enabled"`
	Notifiers    []string `yaml:"notifiers" json:"notifiers"`
	TemplateID   string   `yaml:"template_id" json:"templateId"`                 // 关联的模板ID
	PluginID     string   `yaml:"plugin_id,omitempty" json:"pluginId,omitempty"` // 关联的插件ID
	DefaultImage string   `yaml:"default_image" json:"defaultImage"`             // 默认图片URL
	Auth         *AppAuth `yaml:"auth,omitempty" json:"auth,omitempty"`          // 可选字段
}

// AppAuth 通知应用的认证配置
type AppAuth struct {
	Enabled bool   `yaml:"enabled" json:"enabled"`
	Token   string `yaml:"token" json:"token"`
}

// MessageTemplate 消息模板配置
type MessageTemplate struct {
	ID      string `yaml:"id" json:"id"`           // 模板ID
	Name    string `yaml:"name" json:"name"`       // 模板名称
	Title   string `yaml:"title" json:"title"`     // 标题
	Content string `yaml:"content" json:"content"` // 内容
	Image   string `yaml:"image" json:"image"`     // 图片
	URL     string `yaml:"url" json:"url"`         // 链接
	Targets string `yaml:"targets" json:"targets"` // 目标
}

// ConfigManager 配置管理器（并发安全）
type ConfigManager struct {
	mu         sync.RWMutex
	configFile string
	config     *Config
}

// NewConfigManager 创建配置管理器
func NewConfigManager(configFile string) *ConfigManager {
	return &ConfigManager{
		configFile: configFile,
	}
}

// LoadConfig 从文件加载配置
func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	return &cfg, nil
}

// SaveConfig 保存配置到文件（优先使用临时文件原子替换，保留原文件权限与软链接，回退直接写入以兼容单文件挂载）
func SaveConfig(cfg *Config, filename string) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}

	targetFile := filename
	if linfo, lErr := os.Lstat(filename); lErr == nil && linfo.Mode()&os.ModeSymlink != 0 {
		if resolved, rErr := filepath.EvalSymlinks(filename); rErr == nil {
			targetFile = resolved
		}
	}

	perm := os.FileMode(0644)
	if info, sErr := os.Stat(targetFile); sErr == nil {
		perm = info.Mode().Perm()
	}

	dir := filepath.Dir(targetFile)
	tmpFile, err := os.CreateTemp(dir, ".config-*.yaml.tmp")
	if err == nil {
		tmpName := tmpFile.Name()
		if _, wErr := tmpFile.Write(data); wErr == nil {
			_ = tmpFile.Chmod(perm)
			if cErr := tmpFile.Close(); cErr == nil {
				if rErr := os.Rename(tmpName, targetFile); rErr == nil {
					return nil
				}
			}
		} else {
			_ = tmpFile.Close()
		}
		_ = os.Remove(tmpName)
	}

	if err := os.WriteFile(targetFile, data, perm); err != nil {
		return fmt.Errorf("写入配置文件失败: %w", err)
	}

	return nil
}

func cloneNotifierInstance(in NotifierInstance) NotifierInstance {
	out := NotifierInstance{
		Type:    in.Type,
		Enabled: in.Enabled,
	}
	if in.Config != nil {
		out.Config = make(map[string]interface{}, len(in.Config))
		for k, v := range in.Config {
			// 过滤与外层 yaml:",inline" 冲突的保留键，防止 yaml.Marshal 报重复键错误
			if k == "type" || k == "enabled" {
				continue
			}
			out.Config[k] = v
		}
	}
	return out
}

func cloneNotificationApp(in NotificationApp) NotificationApp {
	out := in
	if in.Notifiers != nil {
		out.Notifiers = append([]string(nil), in.Notifiers...)
	}
	if in.Auth != nil {
		authCopy := *in.Auth
		out.Auth = &authCopy
	}
	return out
}

// Load 加载配置
func (cm *ConfigManager) Load() (*Config, error) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	cfg, err := LoadConfig(cm.configFile)
	if err != nil {
		return nil, err
	}
	if cfg == nil {
		cfg = &Config{}
	}
	needsInitSave := false
	if cfg.Notifiers == nil {
		cfg.Notifiers = make(map[string]NotifierInstance)
		needsInitSave = true
	}
	if cfg.Templates == nil {
		cfg.Templates = make(map[string]MessageTemplate)
		needsInitSave = true
	}
	if cfg.NotificationApps == nil {
		cfg.NotificationApps = make(map[string]NotificationApp)
		needsInitSave = true
	}
	cm.config = cfg
	if needsInitSave {
		_ = SaveConfig(cm.config, cm.configFile)
	}
	return cm.config, nil
}

// Save 保存配置
func (cm *ConfigManager) Save() error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if cm.config == nil {
		return fmt.Errorf("配置未初始化")
	}
	return SaveConfig(cm.config, cm.configFile)
}

// GetConfig 获取配置快照（浅拷贝顶层 map，避免并发读写竞态）
func (cm *ConfigManager) GetConfig() *Config {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	if cm.config == nil {
		return &Config{
			Notifiers:        make(map[string]NotifierInstance),
			Templates:        make(map[string]MessageTemplate),
			NotificationApps: make(map[string]NotificationApp),
		}
	}

	snapshot := &Config{
		Logger:           cm.config.Logger,
		Notifiers:        make(map[string]NotifierInstance, len(cm.config.Notifiers)),
		Templates:        make(map[string]MessageTemplate, len(cm.config.Templates)),
		NotificationApps: make(map[string]NotificationApp, len(cm.config.NotificationApps)),
	}
	for k, v := range cm.config.Notifiers {
		snapshot.Notifiers[k] = cloneNotifierInstance(v)
	}
	for k, v := range cm.config.Templates {
		snapshot.Templates[k] = v
	}
	for k, v := range cm.config.NotificationApps {
		snapshot.NotificationApps[k] = cloneNotificationApp(v)
	}
	return snapshot
}

// GetNotifiers 获取所有通知服务副本
func (cm *ConfigManager) GetNotifiers() map[string]NotifierInstance {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	if cm.config == nil {
		return make(map[string]NotifierInstance)
	}
	res := make(map[string]NotifierInstance, len(cm.config.Notifiers))
	for k, v := range cm.config.Notifiers {
		res[k] = cloneNotifierInstance(v)
	}
	return res
}

// GetNotifier 获取指定通知服务配置副本
func (cm *ConfigManager) GetNotifier(instanceName string) (NotifierInstance, bool) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	if cm.config == nil {
		return NotifierInstance{}, false
	}
	inst, ok := cm.config.Notifiers[instanceName]
	if !ok {
		return NotifierInstance{}, false
	}
	return cloneNotifierInstance(inst), true
}

var sensitiveNotifierKeys = []string{"secret", "app_secret", "bot_token", "access_token", "key"}

// UpsertNotifier 新增或更新单个通知服务实例配置（若传入脱敏占位符 "***" 则保留原密钥）
func (cm *ConfigManager) UpsertNotifier(instanceName string, instance NotifierInstance) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if cm.config == nil {
		return fmt.Errorf("配置未初始化")
	}
	cloned := cloneNotifierInstance(instance)
	if existing, ok := cm.config.Notifiers[instanceName]; ok && existing.Config != nil && cloned.Config != nil {
		for _, k := range sensitiveNotifierKeys {
			if strVal, isStr := cloned.Config[k].(string); isStr && strVal == "***" {
				if oldVal, hasOld := existing.Config[k]; hasOld {
					cloned.Config[k] = oldVal
				}
			}
		}
	}
	cm.config.Notifiers[instanceName] = cloned
	return SaveConfig(cm.config, cm.configFile)
}

// DeleteNotifier 删除通知服务实例
func (cm *ConfigManager) DeleteNotifier(instanceName string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if cm.config == nil {
		return fmt.Errorf("配置未初始化")
	}
	delete(cm.config.Notifiers, instanceName)
	return SaveConfig(cm.config, cm.configFile)
}

// GetTemplates 获取所有模板副本
func (cm *ConfigManager) GetTemplates() map[string]MessageTemplate {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	if cm.config == nil {
		return make(map[string]MessageTemplate)
	}
	res := make(map[string]MessageTemplate, len(cm.config.Templates))
	for k, v := range cm.config.Templates {
		res[k] = v
	}
	return res
}

// GetTemplate 获取单个模板副本
func (cm *ConfigManager) GetTemplate(templateID string) (MessageTemplate, bool) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	if cm.config == nil {
		return MessageTemplate{}, false
	}
	tpl, ok := cm.config.Templates[templateID]
	return tpl, ok
}

// CreateTemplate 创建新模板
func (cm *ConfigManager) CreateTemplate(templateID string, template MessageTemplate) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if cm.config == nil {
		return fmt.Errorf("配置未初始化")
	}
	if _, exists := cm.config.Templates[templateID]; exists {
		return fmt.Errorf("模板 %s 已存在", templateID)
	}

	cm.config.Templates[templateID] = template
	return SaveConfig(cm.config, cm.configFile)
}

// UpdateTemplate 更新单个模板
func (cm *ConfigManager) UpdateTemplate(templateID string, template MessageTemplate) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if cm.config == nil {
		return fmt.Errorf("配置未初始化")
	}
	if _, exists := cm.config.Templates[templateID]; !exists {
		return fmt.Errorf("模板 %s 不存在", templateID)
	}
	template.ID = templateID
	cm.config.Templates[templateID] = template
	return SaveConfig(cm.config, cm.configFile)
}

// UpdateTemplatesConfig 更新模板配置
func (cm *ConfigManager) UpdateTemplatesConfig(templates map[string]MessageTemplate) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if cm.config == nil {
		return fmt.Errorf("配置未初始化")
	}
	copied := make(map[string]MessageTemplate, len(templates))
	for k, v := range templates {
		copied[k] = v
	}
	cm.config.Templates = copied
	return SaveConfig(cm.config, cm.configFile)
}

// DeleteTemplate 删除模板
func (cm *ConfigManager) DeleteTemplate(templateID string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if cm.config == nil {
		return fmt.Errorf("配置未初始化")
	}
	delete(cm.config.Templates, templateID)
	return SaveConfig(cm.config, cm.configFile)
}

// GetAppsUsingTemplate 获取使用指定模板的应用列表
func (cm *ConfigManager) GetAppsUsingTemplate(templateID string) []string {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	if cm.config == nil {
		return nil
	}
	var apps []string
	for appID, app := range cm.config.NotificationApps {
		if app.TemplateID == templateID {
			apps = append(apps, appID)
		}
	}
	return apps
}

// GetNotificationApps 获取所有通知应用副本
func (cm *ConfigManager) GetNotificationApps() map[string]NotificationApp {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	if cm.config == nil {
		return make(map[string]NotificationApp)
	}
	res := make(map[string]NotificationApp, len(cm.config.NotificationApps))
	for k, v := range cm.config.NotificationApps {
		res[k] = cloneNotificationApp(v)
	}
	return res
}

// GetAppByID 根据 AppID 查找通知应用配置及其 map key
func (cm *ConfigManager) GetAppByID(appID string) (NotificationApp, string, bool) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	if cm.config == nil {
		return NotificationApp{}, "", false
	}
	if app, ok := cm.config.NotificationApps[appID]; ok && app.AppID == appID {
		return cloneNotificationApp(app), appID, true
	}
	for mapKey, app := range cm.config.NotificationApps {
		if app.AppID == appID {
			return cloneNotificationApp(app), mapKey, true
		}
	}
	return NotificationApp{}, "", false
}

// UpdateApp 更新应用配置
func (cm *ConfigManager) UpdateApp(appName string, updates map[string]interface{}) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if cm.config == nil {
		return fmt.Errorf("配置未初始化")
	}

	app, exists := cm.config.NotificationApps[appName]
	if !exists {
		return fmt.Errorf("应用 %s 不存在", appName)
	}

	if name, ok := updates["name"].(string); ok {
		app.Name = name
	}
	if description, ok := updates["description"].(string); ok {
		app.Description = description
	}
	if enabled, ok := updates["enabled"].(bool); ok {
		app.Enabled = enabled
	}
	if notifiers, ok := updates["notifiers"].([]interface{}); ok {
		stringNotifiers := make([]string, len(notifiers))
		for i, n := range notifiers {
			if str, ok := n.(string); ok {
				stringNotifiers[i] = str
			}
		}
		app.Notifiers = stringNotifiers
	}
	if templateID, ok := updates["template_id"].(string); ok {
		app.TemplateID = templateID
	}
	if pluginID, ok := updates["plugin_id"].(string); ok {
		app.PluginID = pluginID
	}
	if authData, ok := updates["auth"].(map[string]interface{}); ok {
		if app.Auth == nil {
			app.Auth = &AppAuth{}
		}

		if enabled, ok := authData["enabled"].(bool); ok {
			app.Auth.Enabled = enabled
		}
		if token, ok := authData["token"].(string); ok {
			app.Auth.Token = token
		}
	}

	cm.config.NotificationApps[appName] = app
	return SaveConfig(cm.config, cm.configFile)
}

// UpdateAppConfig 更新应用配置（直接使用 appConfig.AppID）
func (cm *ConfigManager) UpdateAppConfig(appConfig NotificationApp) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if cm.config == nil {
		return fmt.Errorf("配置未初始化")
	}

	if appConfig.AppID == "" {
		return fmt.Errorf("AppID 不能为空")
	}

	var mapKey string
	found := false
	for key, app := range cm.config.NotificationApps {
		if app.AppID == appConfig.AppID {
			mapKey = key
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("应用 %s 不存在", appConfig.AppID)
	}

	cm.config.NotificationApps[mapKey] = cloneNotificationApp(appConfig)
	return SaveConfig(cm.config, cm.configFile)
}

// UpdateNotifiersConfig 更新通知服务配置
func (cm *ConfigManager) UpdateNotifiersConfig(notifiersConfig map[string]NotifierInstance) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if cm.config == nil {
		return fmt.Errorf("配置未初始化")
	}
	copied := make(map[string]NotifierInstance, len(notifiersConfig))
	for k, v := range notifiersConfig {
		copied[k] = cloneNotifierInstance(v)
	}
	cm.config.Notifiers = copied
	return SaveConfig(cm.config, cm.configFile)
}

// CreateApp 创建新应用
func (cm *ConfigManager) CreateApp(appName string, appConfig NotificationApp) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if cm.config == nil {
		return fmt.Errorf("配置未初始化")
	}

	if _, exists := cm.config.NotificationApps[appName]; exists {
		return fmt.Errorf("应用 %s 已存在", appName)
	}
	for _, existing := range cm.config.NotificationApps {
		if existing.AppID == appConfig.AppID {
			return fmt.Errorf("应用 %s 已存在", appConfig.AppID)
		}
	}

	cm.config.NotificationApps[appName] = cloneNotificationApp(appConfig)
	return SaveConfig(cm.config, cm.configFile)
}

// DeleteApp 删除应用
func (cm *ConfigManager) DeleteApp(appName string) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if cm.config == nil {
		return fmt.Errorf("配置未初始化")
	}

	if _, exists := cm.config.NotificationApps[appName]; !exists {
		return fmt.Errorf("应用 %s 不存在", appName)
	}

	delete(cm.config.NotificationApps, appName)
	return SaveConfig(cm.config, cm.configFile)
}

// GetAppsUsingNotifier 获取使用指定通知服务的应用列表
func (cm *ConfigManager) GetAppsUsingNotifier(notifierName string) []string {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	if cm.config == nil {
		return nil
	}

	appsUsingNotifier := []string{}
	for appName, appConfig := range cm.config.NotificationApps {
		for _, notifier := range appConfig.Notifiers {
			if notifier == notifierName {
				appsUsingNotifier = append(appsUsingNotifier, appName)
				break
			}
		}
	}
	return appsUsingNotifier
}

// GetAppsUsingPlugin 获取使用指定插件的应用列表
func (cm *ConfigManager) GetAppsUsingPlugin(pluginID string) []string {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	if cm.config == nil {
		return nil
	}

	var apps []string
	for appName, app := range cm.config.NotificationApps {
		if app.PluginID == pluginID {
			apps = append(apps, appName)
		}
	}
	return apps
}
