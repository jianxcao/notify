package notifier

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jianxcao/notify/backend/pkg/config"
	"github.com/jianxcao/notify/backend/pkg/logger"

	"github.com/go-resty/resty/v2"
	lark "github.com/larksuite/oapi-sdk-go/v3"
	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
)

// FeishuNotifier 飞书通知服务
type FeishuNotifier struct {
	config      config.FeishuConfig
	larkClient  *lark.Client
	restyClient *resty.Client
}

// NewFeishuNotifier 创建飞书通知服务实例（复用连接池并支持代理配置）
func NewFeishuNotifier(cfg config.FeishuConfig) *FeishuNotifier {
	httpClient := &http.Client{
		Timeout: 30 * time.Second,
	}
	if cfg.Proxy != "" {
		if proxyURL, err := url.Parse(cfg.Proxy); err == nil {
			var transport *http.Transport
			if base, ok := http.DefaultTransport.(*http.Transport); ok {
				transport = base.Clone()
			} else {
				transport = &http.Transport{}
			}
			transport.Proxy = http.ProxyURL(proxyURL)
			httpClient.Transport = transport
		} else {
			logger.Warn("飞书代理地址解析失败，将直接连接", "proxy", cfg.Proxy, "error", err)
		}
	}

	restyClient := resty.NewWithClient(httpClient)
	restyClient.SetRetryCount(2)
	restyClient.SetRetryWaitTime(2 * time.Second)

	n := &FeishuNotifier{
		config:      cfg,
		restyClient: restyClient,
	}

	if cfg.AppID != "" && cfg.AppSecret != "" {
		n.larkClient = lark.NewClient(cfg.AppID, cfg.AppSecret, lark.WithHttpClient(httpClient))
	}

	return n
}

// Name 返回服务名称
func (f *FeishuNotifier) Name() string {
	return string(config.FeishuAppBot)
}

// IsEnabled 检查服务是否启用
func (f *FeishuNotifier) IsEnabled() bool {
	return f.config.Enabled
}

// Validate 验证配置
func (f *FeishuNotifier) Validate() error {
	if !f.config.Enabled {
		return nil
	}

	if f.config.AppID == "" || f.config.AppSecret == "" {
		return fmt.Errorf("飞书配置不完整：需要配置AppID和AppSecret")
	}

	return nil
}

// Send 发送通知消息
func (f *FeishuNotifier) Send(ctx context.Context, message *NotificationMessage, targets []string) error {
	if !f.config.Enabled {
		return fmt.Errorf("飞书通知服务未启用")
	}

	if len(targets) == 0 && f.config.Targets != "" {
		targets = strings.Split(f.config.Targets, ",")
	}

	if f.larkClient == nil {
		return fmt.Errorf("飞书客户端未初始化，请检查AppID和AppSecret配置")
	}

	return f.sendAPIMessage(ctx, message, targets)
}

// sendAPIMessage 通过API发送消息（单次构建消息和上传图片，复用到所有目标）
func (f *FeishuNotifier) sendAPIMessage(ctx context.Context, message *NotificationMessage, targets []string) error {
	cleanTargets := normalizeTargets(targets)
	if len(cleanTargets) == 0 {
		return fmt.Errorf("未指定消息发送目标")
	}

	content := f.buildAPIMessageContent(ctx, message)

	for _, target := range cleanTargets {
		receiveIdType := f.getReceiveIdType(target)

		req := larkim.NewCreateMessageReqBuilder().
			ReceiveIdType(receiveIdType).
			Body(larkim.NewCreateMessageReqBodyBuilder().
				ReceiveId(target).
				MsgType("post").
				Content(content).
				Build()).
			Build()

		resp, err := f.larkClient.Im.V1.Message.Create(ctx, req)
		if err != nil {
			return fmt.Errorf("发送消息到 %s 失败: %w", target, err)
		}

		if !resp.Success() {
			logger.Error("飞书发送消息失败", "target", target, "code", resp.Code, "msg", resp.Msg)
			return fmt.Errorf("发送消息到 %s 失败: %s", target, resp.Msg)
		}
	}

	return nil
}

// buildAPIMessageContent 构建API消息内容（rich_text格式）
func (f *FeishuNotifier) buildAPIMessageContent(ctx context.Context, message *NotificationMessage) string {
	content := map[string]interface{}{
		"zh_cn": map[string]interface{}{
			"title":   message.Title,
			"content": f.buildRichTextElements(ctx, message),
		},
	}

	contentBytes, _ := json.Marshal(content)
	return string(contentBytes)
}

func (f *FeishuNotifier) buildImageElement(ctx context.Context, imageURL string) (string, error) {
	imageResp, err := f.restyClient.R().
		SetContext(ctx).
		SetDoNotParseResponse(true).
		Get(imageURL)
	if err != nil {
		return "", err
	}
	rawBody := imageResp.RawBody()
	if rawBody != nil {
		defer rawBody.Close()
	}
	if !imageResp.IsSuccess() {
		return "", fmt.Errorf("拉取图片失败，HTTP状态码: %d", imageResp.StatusCode())
	}

	req := larkim.NewCreateImageReqBuilder().
		Body(larkim.NewCreateImageReqBodyBuilder().
			ImageType("message").
			Image(rawBody).
			Build()).
		Build()

	resp, err := f.larkClient.Im.Image.Create(ctx, req)
	if err != nil {
		return "", err
	}
	if !resp.Success() {
		return "", resp.CodeError
	}
	if resp.Data == nil || resp.Data.ImageKey == nil || *resp.Data.ImageKey == "" {
		return "", fmt.Errorf("飞书返回空的 image_key")
	}

	return *resp.Data.ImageKey, nil
}

// buildRichTextElements 构建富文本元素
func (f *FeishuNotifier) buildRichTextElements(ctx context.Context, message *NotificationMessage) [][]map[string]interface{} {
	elements := [][]map[string]interface{}{}
	if message.Image != "" {
		imageKey, err := f.buildImageElement(ctx, message.Image)
		if err != nil {
			logger.Error("上传飞书图片失败，将降级发送纯文本消息", "image", message.Image, "error", err)
		} else if imageKey != "" {
			elements = append(elements, []map[string]interface{}{
				{
					"tag":       "img",
					"image_key": imageKey,
				},
			})
		}
	}

	if message.Content != "" {
		elements = append(elements, []map[string]interface{}{
			{
				"tag":  "md",
				"text": message.Content,
			},
		})
	}

	if message.Timestamp != "" {
		elements = append(elements, []map[string]interface{}{
			{
				"tag":  "text",
				"text": "时间: " + message.Timestamp,
			},
		})
	}

	if message.URL != "" {
		elements = append(elements, []map[string]interface{}{
			{
				"tag":  "a",
				"text": "查看详情",
				"href": message.URL,
			},
		})
	}

	return elements
}

// getReceiveIdType 根据目标格式判断接收者ID类型
func (f *FeishuNotifier) getReceiveIdType(target string) string {
	if strings.HasPrefix(target, "ou_") {
		return "open_id"
	} else if strings.HasPrefix(target, "on_") {
		return "union_id"
	} else if strings.HasPrefix(target, "oc_") {
		return "chat_id"
	} else if strings.Contains(target, "@") {
		return "email"
	}
	return "user_id"
}
