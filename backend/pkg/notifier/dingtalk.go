package notifier

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/jianxcao/notify/backend/pkg/config"
	"github.com/jianxcao/notify/backend/pkg/utils"

	"github.com/go-resty/resty/v2"
)

// DingTalkNotifier 钉钉通知服务
type DingTalkNotifier struct {
	config config.DingTalkConfig
	client *resty.Client
}

// DingTalkResponse 钉钉API响应结构
type DingTalkResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

// NewDingTalkNotifier 创建钉钉通知服务实例
func NewDingTalkNotifier(cfg config.DingTalkConfig) *DingTalkNotifier {
	client := resty.New()
	client.SetTimeout(30 * time.Second)
	client.SetRetryCount(3)
	client.SetRetryWaitTime(2 * time.Second)

	if cfg.Proxy != "" {
		client.SetProxy(cfg.Proxy)
	}

	return &DingTalkNotifier{
		config: cfg,
		client: client,
	}
}

// Name 返回服务名称
func (d *DingTalkNotifier) Name() string {
	return string(config.DingTalkAppBot)
}

// IsEnabled 检查服务是否启用
func (d *DingTalkNotifier) IsEnabled() bool {
	return d.config.Enabled
}

// Validate 验证配置
func (d *DingTalkNotifier) Validate() error {
	if !d.config.Enabled {
		return nil
	}

	if d.config.AccessToken == "" {
		return fmt.Errorf("钉钉 Access Token 不能为空")
	}

	return nil
}

// generateSign 生成签名
func (d *DingTalkNotifier) generateSign(timestamp int64) (string, error) {
	if d.config.Secret == "" {
		return "", nil
	}

	stringToSign := fmt.Sprintf("%d\n%s", timestamp, d.config.Secret)
	h := hmac.New(sha256.New, []byte(d.config.Secret))
	h.Write([]byte(stringToSign))
	signature := base64.StdEncoding.EncodeToString(h.Sum(nil))

	return url.QueryEscape(signature), nil
}

// Send 发送通知消息
func (d *DingTalkNotifier) Send(ctx context.Context, message *NotificationMessage, targets []string) error {
	if !d.config.Enabled {
		return fmt.Errorf("钉钉通知服务未启用")
	}
	if len(targets) == 0 && d.config.Targets != "" {
		targets = strings.Split(d.config.Targets, ",")
	}
	targets = normalizeTargets(targets)

	queryParams := map[string]string{
		"access_token": d.config.AccessToken,
	}

	if d.config.Secret != "" {
		timestamp := time.Now().UnixMilli()
		sign, err := d.generateSign(timestamp)
		if err != nil {
			return fmt.Errorf("生成签名失败: %w", err)
		}
		queryParams["timestamp"] = fmt.Sprintf("%d", timestamp)
		queryParams["sign"] = sign
	}

	requestBody := d.buildMarkdownMessage(message, targets)
	return d.sendMessage(ctx, queryParams, requestBody)
}

// buildMarkdownMessage 构建Markdown消息
func (d *DingTalkNotifier) buildMarkdownMessage(message *NotificationMessage, targets []string) map[string]interface{} {
	var sb strings.Builder
	if message.Image != "" {
		sb.WriteString(fmt.Sprintf("![](%s)\n\n", message.Image))
	}
	sb.WriteString(message.Content)
	if message.URL != "" {
		sb.WriteString(fmt.Sprintf("\n\n[查看详情](%s)", message.URL))
	}

	requestBody := map[string]interface{}{
		"msgtype": "markdown",
		"markdown": map[string]interface{}{
			"title": message.Title,
			"text":  sb.String(),
		},
	}

	phoneTargets := []string{}
	otherTargets := []string{}
	for _, target := range targets {
		if utils.IsMobilePhone(target) {
			cleanPhone := strings.ReplaceAll(strings.ReplaceAll(target, " ", ""), "-", "")
			phoneTargets = append(phoneTargets, cleanPhone)
		} else {
			otherTargets = append(otherTargets, target)
		}
	}

	if len(targets) > 0 {
		requestBody["at"] = map[string]interface{}{
			"atMobiles": phoneTargets,
			"atUserIds": otherTargets,
			"isAtAll":   false,
		}
	}

	return requestBody
}

// sendMessage 发送消息到钉钉
func (d *DingTalkNotifier) sendMessage(ctx context.Context, queryParams map[string]string, requestBody map[string]interface{}) error {
	var result DingTalkResponse

	resp, err := d.client.R().
		SetContext(ctx).
		SetQueryParams(queryParams).
		SetHeader("Content-Type", "application/json").
		SetBody(requestBody).
		SetResult(&result).
		Post("https://oapi.dingtalk.com/robot/send")

	if err != nil {
		return fmt.Errorf("发送请求失败: %w", err)
	}

	if !resp.IsSuccess() {
		return fmt.Errorf("HTTP请求失败，状态码: %d", resp.StatusCode())
	}

	if result.ErrCode != 0 {
		return fmt.Errorf("发送消息失败: %s", result.ErrMsg)
	}

	return nil
}
