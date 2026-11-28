package notifier

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/jianxcao/notify/backend/pkg/config"

	"github.com/go-resty/resty/v2"
)

// WechatWorkNotifier 企业微信通知服务
type WechatWorkNotifier struct {
	config         config.WechatWorkConfig
	tokenMu        sync.Mutex
	accessToken    string
	tokenExpiresAt time.Time
	client         *resty.Client
	baseURL        string
}

// NewWechatWorkNotifier 创建企业微信通知服务实例
func NewWechatWorkNotifier(cfg config.WechatWorkConfig) *WechatWorkNotifier {
	client := resty.New()
	client.SetTimeout(30 * time.Second)
	client.SetRetryCount(3)
	client.SetRetryWaitTime(2 * time.Second)

	baseURL := "https://qyapi.weixin.qq.com"
	if cfg.Proxy != "" {
		baseURL = strings.TrimSuffix(cfg.Proxy, "/")
	}

	return &WechatWorkNotifier{
		config:  cfg,
		client:  client,
		baseURL: baseURL,
	}
}

// Name 返回服务名称
func (w *WechatWorkNotifier) Name() string {
	return string(config.WechatWorkAPPBot)
}

// IsEnabled 检查服务是否启用
func (w *WechatWorkNotifier) IsEnabled() bool {
	return w.config.Enabled
}

// Validate 验证配置
func (w *WechatWorkNotifier) Validate() error {
	if !w.config.Enabled {
		return nil
	}

	if w.config.CorpID == "" {
		return fmt.Errorf("企业微信 CorpID 不能为空")
	}
	if w.config.AgentID == "" {
		return fmt.Errorf("企业微信 AgentID 不能为空")
	}
	if w.config.Secret == "" {
		return fmt.Errorf("企业微信 Secret 不能为空")
	}

	return nil
}

// TokenResponse 访问令牌响应结构
type TokenResponse struct {
	ErrCode     int    `json:"errcode"`
	ErrMsg      string `json:"errmsg"`
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
}

// MessageResponse 消息发送响应结构
type MessageResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

// getAccessToken 获取访问令牌（带并发安全的内存过期缓存，避免触发企业微信接口频控）
func (w *WechatWorkNotifier) getAccessToken(ctx context.Context, failedToken string) (string, error) {
	w.tokenMu.Lock()
	defer w.tokenMu.Unlock()

	if w.accessToken != "" && w.accessToken != failedToken && time.Now().Before(w.tokenExpiresAt) {
		return w.accessToken, nil
	}

	var result TokenResponse
	resp, err := w.client.R().
		SetContext(ctx).
		SetQueryParams(map[string]string{
			"corpid":     w.config.CorpID,
			"corpsecret": w.config.Secret,
		}).
		SetResult(&result).
		Get(fmt.Sprintf("%s/cgi-bin/gettoken", w.baseURL))
	if err != nil {
		return "", fmt.Errorf("请求失败: %w", err)
	}

	if !resp.IsSuccess() {
		return "", fmt.Errorf("HTTP请求失败，状态码: %d", resp.StatusCode())
	}

	if result.ErrCode != 0 {
		return "", fmt.Errorf("获取访问令牌失败: %s", result.ErrMsg)
	}

	ttl := time.Duration(result.ExpiresIn) * time.Second
	if ttl <= 5*time.Minute {
		ttl = 7000 * time.Second
	} else {
		ttl -= 5 * time.Minute
	}
	w.accessToken = result.AccessToken
	w.tokenExpiresAt = time.Now().Add(ttl)

	return w.accessToken, nil
}

func normalizeTargets(targets []string) []string {
	var res []string
	for _, t := range targets {
		if trimmed := strings.TrimSpace(t); trimmed != "" {
			res = append(res, trimmed)
		}
	}
	return res
}

// Send 发送通知消息
func (w *WechatWorkNotifier) Send(ctx context.Context, message *NotificationMessage, targets []string) error {
	if !w.config.Enabled {
		return fmt.Errorf("企业微信通知服务未启用")
	}
	if len(targets) == 0 && w.config.Targets != "" {
		targets = strings.Split(w.config.Targets, ",")
	}
	targets = normalizeTargets(targets)

	if message.Image != "" {
		return w.sendNewsMessage(ctx, message, targets)
	}

	return w.sendTextMessage(ctx, message, targets)
}

func truncateUTF8Bytes(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	suffix := "..."
	limit := maxBytes - len(suffix)
	if limit <= 0 {
		return s[:maxBytes]
	}
	for limit > 0 && !utf8.RuneStart(s[limit]) {
		limit--
	}
	return s[:limit] + suffix
}

// sendTextMessage 发送文本消息（超过企业微信 2048 字节上限时按 UTF-8 字符边界安全截断）
func (w *WechatWorkNotifier) sendTextMessage(ctx context.Context, message *NotificationMessage, targets []string) error {
	content := fmt.Sprintf("%s\n%s", message.Title, message.Content)
	if message.URL != "" {
		content = fmt.Sprintf("%s\n%s", content, message.URL)
	}
	content = truncateUTF8Bytes(content, 2048)

	requestBody := map[string]interface{}{
		"touser":  "@all",
		"msgtype": "text",
		"agentid": w.config.AgentID,
		"text": map[string]string{
			"content": content,
		},
	}

	if len(targets) > 0 {
		requestBody["touser"] = strings.Join(targets, "|")
	}

	return w.sendMessage(ctx, requestBody)
}

// sendNewsMessage 发送图文消息
func (w *WechatWorkNotifier) sendNewsMessage(ctx context.Context, message *NotificationMessage, targets []string) error {
	linkURL := message.URL
	if linkURL == "" {
		linkURL = message.Image
	}
	title := message.Title
	if strings.TrimSpace(title) == "" {
		title = "通知"
	}

	articles := []map[string]interface{}{
		{
			"title":       title,
			"description": message.Content,
			"url":         linkURL,
			"picurl":      message.Image,
		},
	}

	requestBody := map[string]interface{}{
		"touser":  "@all",
		"msgtype": "news",
		"agentid": w.config.AgentID,
		"news": map[string]interface{}{
			"articles": articles,
		},
	}

	if len(targets) > 0 {
		requestBody["touser"] = strings.Join(targets, "|")
	}

	return w.sendMessage(ctx, requestBody)
}

// sendMessage 发送消息到企业微信（遇到 token 失效时自动刷新重试一次，并发下避免重复刷新）
func (w *WechatWorkNotifier) sendMessage(ctx context.Context, requestBody map[string]interface{}) error {
	token, err := w.getAccessToken(ctx, "")
	if err != nil {
		return fmt.Errorf("获取访问令牌失败: %w", err)
	}

	result, err := w.postMessage(ctx, token, requestBody)
	if err != nil {
		return err
	}

	// 40014: 不合法的 access_token, 42001: access_token 已过期, 40001: 凭证无效
	if result.ErrCode == 40014 || result.ErrCode == 42001 || result.ErrCode == 40001 {
		token, err = w.getAccessToken(ctx, token)
		if err != nil {
			return fmt.Errorf("刷新访问令牌失败: %w", err)
		}
		result, err = w.postMessage(ctx, token, requestBody)
		if err != nil {
			return err
		}
	}

	if result.ErrCode != 0 {
		return fmt.Errorf("发送消息失败: %s", result.ErrMsg)
	}

	return nil
}

func (w *WechatWorkNotifier) postMessage(ctx context.Context, token string, requestBody map[string]interface{}) (*MessageResponse, error) {
	var result MessageResponse

	resp, err := w.client.R().
		SetContext(ctx).
		SetQueryParam("access_token", token).
		SetHeader("Content-Type", "application/json").
		SetBody(requestBody).
		SetResult(&result).
		Post(fmt.Sprintf("%s/cgi-bin/message/send", w.baseURL))

	if err != nil {
		return nil, fmt.Errorf("发送请求失败: %w", err)
	}

	if !resp.IsSuccess() {
		return nil, fmt.Errorf("HTTP请求失败，状态码: %d", resp.StatusCode())
	}

	return &result, nil
}
