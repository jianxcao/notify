package notifier

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jianxcao/notify/backend/pkg/config"

	"github.com/go-resty/resty/v2"
)

// WechatWorkWebhookNotifier 企业微信群机器人通知服务
type WechatWorkWebhookNotifier struct {
	config  config.WechatWorkWebhookConfig
	client  *resty.Client
	baseURL string
}

// NewWechatWorkWebhookNotifier 创建企业微信群机器人通知服务实例
func NewWechatWorkWebhookNotifier(cfg config.WechatWorkWebhookConfig) *WechatWorkWebhookNotifier {
	client := resty.New()
	client.SetTimeout(30 * time.Second)
	client.SetRetryCount(3)
	client.SetRetryWaitTime(2 * time.Second)

	baseURL := "https://qyapi.weixin.qq.com"
	if cfg.Proxy != "" {
		baseURL = strings.TrimSuffix(cfg.Proxy, "/")
	}

	return &WechatWorkWebhookNotifier{
		config:  cfg,
		client:  client,
		baseURL: baseURL,
	}
}

// Name 返回服务名称
func (w *WechatWorkWebhookNotifier) Name() string {
	return string(config.WechatWorkWebhookBot)
}

// IsEnabled 检查服务是否启用
func (w *WechatWorkWebhookNotifier) IsEnabled() bool {
	return w.config.Enabled
}

// Validate 验证配置是否有效
func (w *WechatWorkWebhookNotifier) Validate() error {
	if !w.config.Enabled {
		return nil
	}

	if w.config.Key == "" {
		return fmt.Errorf("企业微信群机器人 Key 不能为空")
	}

	return nil
}

// Send 发送通知消息
func (w *WechatWorkWebhookNotifier) Send(ctx context.Context, message *NotificationMessage, targets []string) error {
	if !w.config.Enabled {
		return fmt.Errorf("企业微信群机器人未启用")
	}
	if err := w.Validate(); err != nil {
		return err
	}

	if message.Image != "" {
		return w.SendNewsdownMessage(ctx, message)
	}
	return w.sendMarkdownMessage(ctx, message)
}

func (w *WechatWorkWebhookNotifier) SendTextMessage(ctx context.Context, message *NotificationMessage) error {
	webhookURL := fmt.Sprintf("%s/cgi-bin/webhook/send?key=%s", w.baseURL, w.config.Key)

	payload := map[string]interface{}{
		"msgtype": "text",
		"text": map[string]interface{}{
			"content": message.Title + "\n" + message.Content,
		},
	}
	resp, err := w.client.R().
		SetContext(ctx).
		SetHeader("Content-Type", "application/json").
		SetBody(payload).
		Post(webhookURL)

	if err != nil {
		return fmt.Errorf("发送企业微信群机器人消息失败: %w", err)
	}

	return w.checkResp(resp)
}

func (w *WechatWorkWebhookNotifier) SendNewsdownMessage(ctx context.Context, message *NotificationMessage) error {
	webhookURL := fmt.Sprintf("%s/cgi-bin/webhook/send?key=%s", w.baseURL, w.config.Key)
	linkURL := message.URL
	if linkURL == "" {
		linkURL = message.Image
	}
	title := message.Title
	if strings.TrimSpace(title) == "" {
		title = "通知"
	}

	payload := map[string]interface{}{
		"msgtype": "news",
		"news": map[string]interface{}{
			"articles": []map[string]interface{}{
				{
					"title":       title,
					"description": message.Content,
					"url":         linkURL,
					"picurl":      message.Image,
				},
			},
		},
	}

	resp, err := w.client.R().
		SetContext(ctx).
		SetHeader("Content-Type", "application/json").
		SetBody(payload).
		Post(webhookURL)

	if err != nil {
		return fmt.Errorf("发送企业微信群机器人消息失败: %w", err)
	}

	return w.checkResp(resp)
}

func (w *WechatWorkWebhookNotifier) sendMarkdownMessage(ctx context.Context, message *NotificationMessage) error {
	var content strings.Builder
	if message.Image != "" {
		content.WriteString(fmt.Sprintf("![%s](%s)\n\n", message.Title, message.Image))
	}
	if message.Title != "" {
		content.WriteString(fmt.Sprintf("**%s**\n\n", message.Title))
	}
	if message.Content != "" {
		content.WriteString(message.Content)
		content.WriteString("\n\n")
	}
	if message.URL != "" {
		content.WriteString(fmt.Sprintf("[查看详情](%s)\n\n", message.URL))
	}
	if message.Timestamp != "" {
		content.WriteString(fmt.Sprintf("⏰ %s", message.Timestamp))
	}

	webhookURL := fmt.Sprintf("%s/cgi-bin/webhook/send?key=%s", w.baseURL, w.config.Key)

	payload := map[string]interface{}{
		"msgtype": "markdown_v2",
		"markdown_v2": map[string]interface{}{
			"content": content.String(),
		},
	}

	resp, err := w.client.R().
		SetContext(ctx).
		SetHeader("Content-Type", "application/json").
		SetBody(payload).
		Post(webhookURL)

	if err != nil {
		return fmt.Errorf("发送企业微信群机器人消息失败: %w", err)
	}

	return w.checkResp(resp)
}

func (w *WechatWorkWebhookNotifier) checkResp(resp *resty.Response) error {
	if resp.StatusCode() != 200 {
		return fmt.Errorf("企业微信群机器人API返回错误状态码: %d, 响应: %s", resp.StatusCode(), resp.String())
	}

	var result map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return fmt.Errorf("解析企业微信群机器人响应失败: %w", err)
	}

	if errcode, ok := result["errcode"].(float64); ok && errcode != 0 {
		errmsg, _ := result["errmsg"].(string)
		return fmt.Errorf("企业微信群机器人返回错误: errcode=%v, errmsg=%s", errcode, errmsg)
	}
	return nil
}
