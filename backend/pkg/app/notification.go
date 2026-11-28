package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"text/template"
	"time"

	"github.com/jianxcao/notify/backend/pkg/builtinplugins/emby"
	"github.com/jianxcao/notify/backend/pkg/config"
	"github.com/jianxcao/notify/backend/pkg/logger"
	"github.com/jianxcao/notify/backend/pkg/notifier"
	"github.com/jianxcao/notify/backend/pkg/pluginmgr"
)

var funcMap = template.FuncMap{
	"upper":         strings.ToUpper,
	"lower":         strings.ToLower,
	"trim":          strings.TrimSpace,
	"strContains":   strings.Contains,
	"hasSuffix":     strings.HasSuffix,
	"hasPrefix":     strings.HasPrefix,
	"strHasSuffix":  strings.HasSuffix,
	"strHasPrefix":  strings.HasPrefix,
	"strIndex":      strings.Index,
	"strLastIndex":  strings.LastIndex,
	"strReplace":    strings.Replace,
	"strReplaceAll": strings.ReplaceAll,
	"strSplit":      strings.Split,
	"strJoin":       strings.Join,
	// 时间格式化函数
	"formatTime": func(timeStr string, layout string) string {
		if timeStr == "" {
			return ""
		}
		t, err := time.Parse(time.RFC3339, timeStr)
		if err != nil {
			t, err = time.Parse(time.RFC3339Nano, timeStr)
			if err != nil {
				return timeStr
			}
		}
		return t.Local().Format(layout)
	},
	"formatTimeUTC": func(timeStr string, layout string) string {
		if timeStr == "" {
			return ""
		}
		t, err := time.Parse(time.RFC3339, timeStr)
		if err != nil {
			t, err = time.Parse(time.RFC3339Nano, timeStr)
			if err != nil {
				return timeStr
			}
		}
		return t.Format(layout)
	},
	// 数学运算函数
	"mul": func(a, b interface{}) float64 {
		return toFloat64(a) * toFloat64(b)
	},
	"div": func(a, b interface{}) float64 {
		y := toFloat64(b)
		if y == 0 {
			return 0
		}
		return toFloat64(a) / y
	},
}

func toFloat64(v interface{}) float64 {
	switch val := v.(type) {
	case int:
		return float64(val)
	case int64:
		return float64(val)
	case float64:
		return val
	case float32:
		return float64(val)
	case json.Number:
		f, _ := val.Float64()
		return f
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSpace(val), 64)
		return f
	default:
		return 0
	}
}

func parseRenderedTargets(targetsStr string) []string {
	trimmed := strings.TrimSpace(targetsStr)
	if trimmed == "" {
		return nil
	}
	// 兼容请求体传入 JSON 数组（如 ["u1","u2"] 经 Go 模板渲染为 "[u1 u2]" 或原样 JSON 数组字符串）
	if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
		var jsonArr []string
		if err := json.Unmarshal([]byte(trimmed), &jsonArr); err == nil {
			var res []string
			for _, item := range jsonArr {
				if s := strings.TrimSpace(item); s != "" {
					res = append(res, s)
				}
			}
			return res
		}
		inner := strings.TrimSpace(trimmed[1 : len(trimmed)-1])
		if inner == "" {
			return nil
		}
		return strings.FieldsFunc(inner, func(r rune) bool {
			return r == ',' || r == ' ' || r == '\t' || r == '\n' || r == '\r'
		})
	}

	var targets []string
	for _, part := range strings.Split(trimmed, ",") {
		if s := strings.TrimSpace(part); s != "" {
			targets = append(targets, s)
		}
	}
	return targets
}

// NotificationApp 通知应用
type NotificationApp struct {
	mu            sync.RWMutex
	configManager *config.ConfigManager
	notifiers     map[string]notifier.Notifier
	pluginManager *pluginmgr.Manager
	tmplCache     sync.Map // map[string]*template.Template 缓存已编译模板
}

// NewNotificationApp 创建通知应用实例
func NewNotificationApp(configManager *config.ConfigManager) *NotificationApp {
	app := &NotificationApp{
		configManager: configManager,
		notifiers:     make(map[string]notifier.Notifier),
	}

	// 初始化通知服务
	app.InitNotifiers()

	// 初始化插件管理器
	app.InitPlugins()

	return app
}

// InvalidateTemplateCache 清空已编译模板缓存（在模板更新或删除时调用）
func (app *NotificationApp) InvalidateTemplateCache() {
	app.tmplCache.Clear()
}

// InitNotifiers 初始化或热重载通知服务（原子替换 map，确保禁用/删除的通知服务立即生效且无并发竞态）
func (app *NotificationApp) InitNotifiers() {
	notifiersCfg := app.configManager.GetNotifiers()
	newNotifiers := make(map[string]notifier.Notifier, len(notifiersCfg))

	for instanceName, instance := range notifiersCfg {
		if !instance.Enabled {
			continue
		}

		switch instance.Type {
		case config.WechatWorkAPPBot:
			if cfg, err := app.parseWechatWorkConfig(instance.Config); err == nil {
				cfg.Enabled = instance.Enabled
				newNotifiers[instanceName] = notifier.NewWechatWorkNotifier(cfg)
			}
		case config.WechatWorkWebhookBot:
			if cfg, err := app.parseWechatWorkWebhookConfig(instance.Config); err == nil {
				cfg.Enabled = instance.Enabled
				newNotifiers[instanceName] = notifier.NewWechatWorkWebhookNotifier(cfg)
			}
		case config.TelegramAppBot:
			if cfg, err := app.parseTelegramConfig(instance.Config); err == nil {
				cfg.Enabled = instance.Enabled
				newNotifiers[instanceName] = notifier.NewTelegramNotifier(cfg)
			}
		case config.DingTalkAppBot:
			if cfg, err := app.parseDingTalkConfig(instance.Config); err == nil {
				cfg.Enabled = instance.Enabled
				newNotifiers[instanceName] = notifier.NewDingTalkNotifier(cfg)
			}
		case config.FeishuAppBot:
			if cfg, err := app.parseFeishuConfig(instance.Config); err == nil {
				cfg.Enabled = instance.Enabled
				newNotifiers[instanceName] = notifier.NewFeishuNotifier(cfg)
			}
		}
	}

	app.mu.Lock()
	app.notifiers = newNotifiers
	app.mu.Unlock()

	logger.Debug("通知服务初始化完成", "enabledCount", len(newNotifiers))
}

// parseWechatWorkConfig 解析企业微信配置
func (app *NotificationApp) parseWechatWorkConfig(configData map[string]interface{}) (config.WechatWorkConfig, error) {
	cfg := config.WechatWorkConfig{}

	if corpID, ok := configData["corp_id"].(string); ok {
		cfg.CorpID = strings.TrimSpace(corpID)
	}
	if agentID, ok := configData["agent_id"].(string); ok {
		cfg.AgentID = strings.TrimSpace(agentID)
	}
	if secret, ok := configData["secret"].(string); ok {
		cfg.Secret = strings.TrimSpace(secret)
	}
	if proxy, ok := configData["proxy"].(string); ok {
		cfg.Proxy = strings.TrimSpace(proxy)
	}
	if targets, ok := configData["targets"].(string); ok {
		cfg.Targets = strings.TrimSpace(targets)
	}

	if cfg.CorpID == "" || cfg.AgentID == "" || cfg.Secret == "" {
		return cfg, fmt.Errorf("企业微信配置不完整")
	}

	return cfg, nil
}

// parseTelegramConfig 解析Telegram配置
func (app *NotificationApp) parseTelegramConfig(configData map[string]interface{}) (config.TelegramConfig, error) {
	cfg := config.TelegramConfig{}

	if botToken, ok := configData["bot_token"].(string); ok {
		cfg.BotToken = strings.TrimSpace(botToken)
	}
	if chatID, ok := configData["chat_id"].(string); ok {
		cfg.ChatID = strings.TrimSpace(chatID)
	}
	if proxy, ok := configData["proxy"].(string); ok {
		cfg.Proxy = strings.TrimSpace(proxy)
	}

	if cfg.BotToken == "" {
		return cfg, fmt.Errorf("Telegram配置不完整")
	}

	return cfg, nil
}

// parseWechatWorkWebhookConfig 解析企业微信群机器人配置
func (app *NotificationApp) parseWechatWorkWebhookConfig(configData map[string]interface{}) (config.WechatWorkWebhookConfig, error) {
	cfg := config.WechatWorkWebhookConfig{}

	if key, ok := configData["key"].(string); ok {
		cfg.Key = strings.TrimSpace(key)
	}
	if proxy, ok := configData["proxy"].(string); ok {
		cfg.Proxy = strings.TrimSpace(proxy)
	}

	if cfg.Key == "" {
		return cfg, fmt.Errorf("企业微信群机器人配置不完整：缺少 key")
	}

	return cfg, nil
}

// parseDingTalkConfig 解析钉钉配置
func (app *NotificationApp) parseDingTalkConfig(configData map[string]interface{}) (config.DingTalkConfig, error) {
	cfg := config.DingTalkConfig{}

	if accessToken, ok := configData["access_token"].(string); ok {
		cfg.AccessToken = strings.TrimSpace(accessToken)
	}
	if secret, ok := configData["secret"].(string); ok {
		cfg.Secret = strings.TrimSpace(secret)
	}
	if proxy, ok := configData["proxy"].(string); ok {
		cfg.Proxy = strings.TrimSpace(proxy)
	}
	if targets, ok := configData["targets"].(string); ok {
		cfg.Targets = strings.TrimSpace(targets)
	}

	if cfg.AccessToken == "" {
		return cfg, fmt.Errorf("钉钉配置不完整")
	}

	return cfg, nil
}

// parseFeishuConfig 解析飞书配置
func (app *NotificationApp) parseFeishuConfig(configData map[string]interface{}) (config.FeishuConfig, error) {
	cfg := config.FeishuConfig{}

	if appID, ok := configData["app_id"].(string); ok {
		cfg.AppID = strings.TrimSpace(appID)
	}
	if appSecret, ok := configData["app_secret"].(string); ok {
		cfg.AppSecret = strings.TrimSpace(appSecret)
	}
	if proxy, ok := configData["proxy"].(string); ok {
		cfg.Proxy = strings.TrimSpace(proxy)
	}
	if targets, ok := configData["targets"].(string); ok {
		cfg.Targets = strings.TrimSpace(targets)
	}

	if cfg.AppID == "" || cfg.AppSecret == "" {
		return cfg, fmt.Errorf("飞书配置不完整：需要配置AppID和AppSecret")
	}

	return cfg, nil
}

// InitPlugins 初始化插件系统（注册内置插件并扫描加载外部 .so 插件）
func (app *NotificationApp) InitPlugins() {
	app.pluginManager = pluginmgr.NewManager(config.EnvCfg.PLUGINS_DIR)
	if err := app.pluginManager.RegisterBuiltin(pluginmgr.BuiltinPlugin{
		Instance:      &emby.EmbyPlugin{},
		DefaultConfig: emby.DefaultConfigJSON(),
	}); err != nil {
		logger.Error("注册内置Emby插件失败", "error", err)
	}

	if err := app.pluginManager.LoadAll(); err != nil {
		logger.Error("加载插件失败", "error", err)
		return
	}
}

// Send 发送通知
func (app *NotificationApp) Send(ctx context.Context, appConfig config.NotificationApp, req *map[string]any) error {
	if req == nil {
		empty := make(map[string]any)
		req = &empty
	}
	latestApp, _, exists := app.configManager.GetAppByID(appConfig.AppID)
	if !exists {
		return fmt.Errorf("通知应用 %s 不存在", appConfig.AppID)
	}

	if !latestApp.Enabled {
		return fmt.Errorf("通知应用 %s 未启用", latestApp.Name)
	}

	// 检查是否配置了插件，优先使用插件处理
	if latestApp.PluginID != "" {
		return app.sendWithPlugin(ctx, latestApp, req)
	}

	// 如果没有配置插件，使用模板处理
	return app.sendWithTemplate(ctx, latestApp, req)
}

// sendWithPlugin 使用插件处理并发送通知
func (app *NotificationApp) sendWithPlugin(ctx context.Context, appConfig config.NotificationApp, req *map[string]any) error {
	if app.pluginManager == nil {
		return fmt.Errorf("插件管理器未初始化")
	}

	if !app.pluginManager.IsPluginEnabled(appConfig.PluginID) {
		return fmt.Errorf("插件 %s 不存在或未启用", appConfig.PluginID)
	}

	output, err := app.pluginManager.ProcessChain(ctx, appConfig.PluginID, *req)
	if err != nil {
		return fmt.Errorf("插件处理失败: %w", err)
	}
	if output == nil || !output.IsNotify {
		logger.Info("插件结果不需要通知", "pluginId", appConfig.PluginID)
		return nil
	}

	message := &notifier.NotificationMessage{
		Title:     output.Title,
		Content:   output.Content,
		Image:     output.Image,
		URL:       output.URL,
		Timestamp: time.Now().Format("2006-01-02 15:04:05"),
	}

	if message.Image == "" {
		message.Image = appConfig.DefaultImage
	}

	var targets []string
	if len(output.Targets) > 0 {
		targets = output.Targets
	}

	return app.sendToNotifiers(ctx, appConfig, message, targets)
}

// sendWithTemplate 使用模板处理并发送通知
func (app *NotificationApp) sendWithTemplate(ctx context.Context, appConfig config.NotificationApp, req *map[string]any) error {
	tmplCfg, err := app.getTemplateContent(appConfig.TemplateID)
	if err != nil {
		return fmt.Errorf("获取模板失败: %w", err)
	}

	title, err := app.renderTemplate(appConfig.TemplateID+"_title", tmplCfg.Title, req)
	if err != nil {
		return fmt.Errorf("渲染标题模板失败: %w", err)
	}

	content, err := app.renderTemplate(appConfig.TemplateID+"_content", tmplCfg.Content, req)
	if err != nil {
		return fmt.Errorf("渲染内容模板失败: %w", err)
	}

	urlStr, err := app.renderTemplate(appConfig.TemplateID+"_url", tmplCfg.URL, req)
	if err != nil {
		logger.Warn("渲染链接模板失败", "templateId", appConfig.TemplateID, "error", err)
	}

	image, err := app.renderTemplate(appConfig.TemplateID+"_image", tmplCfg.Image, req)
	if err != nil {
		logger.Warn("渲染图片模板失败", "templateId", appConfig.TemplateID, "error", err)
	}
	image = strings.TrimSpace(image)
	if image == "" {
		image = appConfig.DefaultImage
	}

	targetsStr, err := app.renderTemplate(appConfig.TemplateID+"_targets", tmplCfg.Targets, req)
	if err != nil {
		logger.Warn("渲染目标模板失败", "templateId", appConfig.TemplateID, "error", err)
	}
	targets := parseRenderedTargets(targetsStr)

	message := &notifier.NotificationMessage{
		Title:     title,
		Content:   content,
		Image:     image,
		URL:       strings.TrimSpace(urlStr),
		Timestamp: time.Now().Format("2006-01-02 15:04:05"),
	}

	return app.sendToNotifiers(ctx, appConfig, message, targets)
}

// sendToNotifiers 发送消息到所有配置的通知服务
func (app *NotificationApp) sendToNotifiers(ctx context.Context, appConfig config.NotificationApp, message *notifier.NotificationMessage, targets []string) error {
	if len(appConfig.Notifiers) == 0 {
		return fmt.Errorf("通知应用 %s 未配置任何通知服务", appConfig.Name)
	}

	const maxConcurrentNotifiers = 10

	var (
		errors    []error
		errorsMux sync.Mutex
		wg        sync.WaitGroup
		semaphore = make(chan struct{}, maxConcurrentNotifiers)
	)

	app.mu.RLock()
	notifiersSnapshot := app.notifiers
	app.mu.RUnlock()

	for _, notifierName := range appConfig.Notifiers {
		notifierInstance, exists := notifiersSnapshot[notifierName]
		if !exists {
			errorsMux.Lock()
			errors = append(errors, fmt.Errorf("通知服务 %s 不存在或未启用", notifierName))
			errorsMux.Unlock()
			continue
		}

		if !notifierInstance.IsEnabled() {
			errorsMux.Lock()
			errors = append(errors, fmt.Errorf("通知服务 %s 未启用", notifierName))
			errorsMux.Unlock()
			continue
		}

		wg.Add(1)
		go func(name string, n notifier.Notifier) {
			defer wg.Done()

			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			if err := n.Send(ctx, message, targets); err != nil {
				errorsMux.Lock()
				errors = append(errors, fmt.Errorf("通知服务 %s 发送失败: %w", name, err))
				errorsMux.Unlock()
			}
		}(notifierName, notifierInstance)
	}

	wg.Wait()

	if len(errors) > 0 {
		var sb strings.Builder
		for i, err := range errors {
			if i > 0 {
				sb.WriteString("\n ")
			}
			sb.WriteString(err.Error())
		}
		return fmt.Errorf("发送通知时发生错误: %s", sb.String())
	}

	return nil
}

// renderTemplate 渲染消息模板（带已编译模板缓存）
func (app *NotificationApp) renderTemplate(name, templateStr string, data *map[string]any) (string, error) {
	if templateStr == "" {
		return "", nil
	}

	var tmpl *template.Template
	if cached, ok := app.tmplCache.Load(templateStr); ok {
		tmpl = cached.(*template.Template)
	} else {
		parsed, err := template.New(name).Funcs(funcMap).Parse(templateStr)
		if err != nil {
			return "", fmt.Errorf("解析模板失败: %w", err)
		}
		actual, _ := app.tmplCache.LoadOrStore(templateStr, parsed)
		tmpl = actual.(*template.Template)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, *data); err != nil {
		return "", fmt.Errorf("执行模板失败: %w", err)
	}
	txt := strings.ReplaceAll(buf.String(), "<no value>", "")
	return txt, nil
}

// GetNotificationApps 获取所有通知应用
func (app *NotificationApp) GetNotificationApps() map[string]config.NotificationApp {
	return app.configManager.GetNotificationApps()
}

// GetNotifiers 获取所有已启用通知服务副本
func (app *NotificationApp) GetNotifiers() map[string]notifier.Notifier {
	app.mu.RLock()
	defer app.mu.RUnlock()

	res := make(map[string]notifier.Notifier, len(app.notifiers))
	for k, v := range app.notifiers {
		res[k] = v
	}
	return res
}

// GetPluginManager 获取插件管理器
func (app *NotificationApp) GetPluginManager() *pluginmgr.Manager {
	return app.pluginManager
}

// getTemplateContent 根据模板ID获取模板内容
func (app *NotificationApp) getTemplateContent(templateID string) (*config.MessageTemplate, error) {
	if templateID == "" {
		return nil, fmt.Errorf("模板ID不能为空")
	}

	tmpl, exists := app.configManager.GetTemplate(templateID)
	if !exists {
		return nil, fmt.Errorf("模板ID '%s' 不存在", templateID)
	}

	return &tmpl, nil
}

// ValidateConfig 验证配置
func (app *NotificationApp) ValidateConfig() error {
	notifiersCfg := app.configManager.GetNotifiers()
	for instanceName, instance := range notifiersCfg {
		if !instance.Enabled {
			continue
		}

		switch instance.Type {
		case config.WechatWorkAPPBot:
			if _, err := app.parseWechatWorkConfig(instance.Config); err != nil {
				return fmt.Errorf("通知服务实例 %s (企业微信应用) 配置错误: %v", instanceName, err)
			}
		case config.WechatWorkWebhookBot:
			if _, err := app.parseWechatWorkWebhookConfig(instance.Config); err != nil {
				return fmt.Errorf("通知服务实例 %s (企业微信群机器人) 配置错误: %v", instanceName, err)
			}
		case config.TelegramAppBot:
			if _, err := app.parseTelegramConfig(instance.Config); err != nil {
				return fmt.Errorf("通知服务实例 %s (Telegram) 配置错误: %v", instanceName, err)
			}
		case config.DingTalkAppBot:
			if _, err := app.parseDingTalkConfig(instance.Config); err != nil {
				return fmt.Errorf("通知服务实例 %s (钉钉) 配置错误: %v", instanceName, err)
			}
		case config.FeishuAppBot:
			if _, err := app.parseFeishuConfig(instance.Config); err != nil {
				return fmt.Errorf("通知服务实例 %s (飞书) 配置错误: %v", instanceName, err)
			}
		default:
			return fmt.Errorf("通知服务实例 %s 使用了未知的类型: %s", instanceName, instance.Type)
		}
	}

	appsCfg := app.configManager.GetNotificationApps()
	for name, appConfig := range appsCfg {
		if !appConfig.Enabled {
			continue
		}

		if appConfig.AppID == "" {
			return fmt.Errorf("通知应用 %s 的 app_id 不能为空", name)
		}

		for _, notifierName := range appConfig.Notifiers {
			if _, exists := notifiersCfg[notifierName]; !exists {
				return fmt.Errorf("通知应用 %s 引用了不存在的通知服务实例: %s", name, notifierName)
			}
		}

		if appConfig.Auth != nil && appConfig.Auth.Enabled && appConfig.Auth.Token == "" {
			return fmt.Errorf("通知应用 %s 启用了认证但未配置token", name)
		}
	}

	return nil
}
