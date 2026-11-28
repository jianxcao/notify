package notifier

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jianxcao/notify/backend/pkg/config"
	"github.com/jianxcao/notify/backend/pkg/logger"

	"github.com/go-resty/resty/v2"
)

// TelegramNotifier Telegram通知服务
type TelegramNotifier struct {
	config config.TelegramConfig
	client *resty.Client
}

// TelegramResponse Telegram API响应结构
type TelegramResponse struct {
	OK          bool   `json:"ok"`
	Description string `json:"description,omitempty"`
	ErrorCode   int    `json:"error_code,omitempty"`
}

// NewTelegramNotifier 创建Telegram通知服务实例
func NewTelegramNotifier(cfg config.TelegramConfig) *TelegramNotifier {
	client := resty.New()
	client.SetTimeout(30 * time.Second)
	client.SetRetryCount(3)
	client.SetRetryWaitTime(2 * time.Second)

	if cfg.Proxy != "" {
		client.SetProxy(cfg.Proxy)
	}

	return &TelegramNotifier{
		config: cfg,
		client: client,
	}
}

// Name 返回服务名称
func (t *TelegramNotifier) Name() string {
	return "telegram"
}

// IsEnabled 检查服务是否启用
func (t *TelegramNotifier) IsEnabled() bool {
	return t.config.Enabled
}

// Validate 验证配置
func (t *TelegramNotifier) Validate() error {
	if !t.config.Enabled {
		return nil
	}

	if t.config.BotToken == "" {
		return fmt.Errorf("telegram Bot Token 不能为空")
	}
	if t.config.ChatID == "" {
		return fmt.Errorf("telegram Chat ID 不能为空")
	}

	return nil
}

// Send 发送通知消息
func (t *TelegramNotifier) Send(ctx context.Context, message *NotificationMessage, targets []string) error {
	if !t.config.Enabled {
		return fmt.Errorf("Telegram通知服务未启用")
	}

	var rawUsers []string
	if len(targets) > 0 {
		rawUsers = targets
	} else if t.config.ChatID != "" {
		rawUsers = strings.Split(t.config.ChatID, ",")
	}
	users := normalizeTargets(rawUsers)
	if len(users) == 0 {
		return fmt.Errorf("Telegram 未指定有效的 Chat ID")
	}

	for _, user := range users {
		if message.Image != "" {
			if err := t.sendPhotoMessage(ctx, user, message); err != nil {
				return fmt.Errorf("发送图片消息失败: %w", err)
			}
		} else {
			if err := t.sendTextMessage(ctx, user, message); err != nil {
				return fmt.Errorf("发送文本消息失败: %w", err)
			}
		}
	}

	return nil
}

func truncateRunes(s string, maxRunes int) string {
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	runes := []rune(s)
	if maxRunes <= 3 {
		return string(runes[:maxRunes])
	}
	return string(runes[:maxRunes-3]) + "..."
}

// sendTextMessage 发送文本消息（超过 4096 字符自动安全截断，Markdown 解析失败自动降级纯文本）
func (t *TelegramNotifier) sendTextMessage(ctx context.Context, chatID string, message *NotificationMessage) error {
	content := truncateRunes(fmt.Sprintf("*%s*\n\n%s", message.Title, message.Content), 4096)
	apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", t.config.BotToken)

	requestBody := map[string]interface{}{
		"chat_id":    chatID,
		"text":       content,
		"parse_mode": "Markdown",
	}

	if message.URL != "" {
		requestBody["reply_markup"] = map[string]interface{}{
			"inline_keyboard": [][]map[string]interface{}{
				{
					{
						"text": "🔗 查看详情",
						"url":  message.URL,
					},
				},
			},
		}
	}

	err := t.sendRequest(ctx, apiURL, requestBody)
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "parse entities") {
		delete(requestBody, "parse_mode")
		requestBody["text"] = truncateRunes(fmt.Sprintf("%s\n\n%s", message.Title, message.Content), 4096)
		return t.sendRequest(ctx, apiURL, requestBody)
	}
	return err
}

// sendPhotoMessage 发送图片消息（caption 超过 1024 字符自动安全截断，Markdown 解析失败自动降级纯文本）
func (t *TelegramNotifier) sendPhotoMessage(ctx context.Context, chatID string, message *NotificationMessage) error {
	caption := truncateRunes(fmt.Sprintf("*%s*\n\n%s", message.Title, message.Content), 1024)
	apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/sendPhoto", t.config.BotToken)

	requestBody := map[string]interface{}{
		"chat_id":    chatID,
		"photo":      message.Image,
		"caption":    caption,
		"parse_mode": "Markdown",
	}

	if message.URL != "" {
		requestBody["reply_markup"] = map[string]interface{}{
			"inline_keyboard": [][]map[string]interface{}{
				{
					{
						"text": "🔗 查看详情",
						"url":  message.URL,
					},
				},
			},
		}
	}

	err := t.sendRequest(ctx, apiURL, requestBody)
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "parse entities") {
		delete(requestBody, "parse_mode")
		requestBody["caption"] = truncateRunes(fmt.Sprintf("%s\n\n%s", message.Title, message.Content), 1024)
		return t.sendRequest(ctx, apiURL, requestBody)
	}
	return err
}

// sendRequest 发送HTTP请求
func (t *TelegramNotifier) sendRequest(ctx context.Context, apiURL string, requestBody map[string]interface{}) error {
	var result TelegramResponse

	resp, err := t.client.R().
		SetContext(ctx).
		SetHeader("Content-Type", "application/json").
		SetBody(requestBody).
		SetResult(&result).
		SetError(&result).
		Post(apiURL)

	if err != nil {
		return fmt.Errorf("发送请求失败: %w", err)
	}
	logger.Debug("telegram response", "body", string(resp.Body()))

	if !resp.IsSuccess() {
		if result.Description != "" {
			return fmt.Errorf("发送消息失败: %s (错误代码: %d)", result.Description, result.ErrorCode)
		}
		return fmt.Errorf("HTTP请求失败，状态码: %d", resp.StatusCode())
	}

	if !result.OK {
		return fmt.Errorf("发送消息失败: %s (错误代码: %d)", result.Description, result.ErrorCode)
	}

	return nil
}
