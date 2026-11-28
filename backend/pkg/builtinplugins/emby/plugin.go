package emby

import (
	"context"
	_ "embed"
	"fmt"
	"strings"
	"time"

	"github.com/jianxcao/notify/backend/pkg/logger"
	"github.com/jianxcao/notify/backend/pkg/pluginsdk"
	"github.com/mitchellh/mapstructure"
)

//go:embed setting.json
var defaultSettingJSON []byte

// DefaultConfigJSON 返回内嵌的默认 setting.json 配置字节副本
func DefaultConfigJSON() []byte {
	return append([]byte(nil), defaultSettingJSON...)
}

// EmbyPlugin 内置 Emby 通知解析插件
type EmbyPlugin struct{}

func (p *EmbyPlugin) ID() string { return "emby" }

func (p *EmbyPlugin) DefaultSettings() map[string]any {
	setting := Settings{
		IsShowTime:     true,
		IsShowUser:     true,
		IsShowDevice:   true,
		IsShowIP:       true,
		IsShowProgress: true,
		IsShowType:     true,
		IsShowYear:     true,
		IsShowSeason:   true,
		PreferURLNames: []string{"MovieDb", "IMDb", "Trakt"},
		Targets:        "",
		ImageSource:    "remote",
		EmbyBaseURL:    "",
		EmbyAPIKey:     "",
		LinkSource:     "emby",
	}
	res := map[string]any{}
	if err := mapstructure.Decode(setting, &res); err != nil {
		logger.Error("Emby默认设置解码失败", "error", err)
		return map[string]any{}
	}
	return res
}

func (p *EmbyPlugin) Process(ctx context.Context, input map[string]any, settings map[string]any) (*pluginsdk.Output, error) {
	logger.Debug("处理Emby事件", "input", input)
	isNotify := true

	var evt EmbyEvent
	decCfg := &mapstructure.DecoderConfig{
		Result:           &evt,
		TagName:          "mapstructure",
		WeaklyTypedInput: true,
	}
	decoder, err := mapstructure.NewDecoder(decCfg)
	if err != nil {
		return nil, fmt.Errorf("创建解码器失败: %w", err)
	}
	if err := decoder.Decode(input); err != nil {
		return nil, fmt.Errorf("输入解码失败: %w", err)
	}

	var cfg Settings
	cfgDec, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		Result:           &cfg,
		TagName:          "mapstructure",
		WeaklyTypedInput: true,
	})
	if err != nil {
		return nil, fmt.Errorf("创建设置解码器失败: %w", err)
	}
	if err := cfgDec.Decode(settings); err != nil {
		return nil, fmt.Errorf("设置解码失败: %w", err)
	}

	notifyEmbyUsers := strings.TrimSpace(cfg.NotifyEmbyUsers)
	if notifyEmbyUsers != "" && evt.User != nil && strings.TrimSpace(evt.User.Name) != "" {
		evtUser := strings.TrimSpace(evt.User.Name)
		users := strings.Split(notifyEmbyUsers, ",")
		if len(users) > 0 {
			isHave := false
			for _, user := range users {
				if strings.TrimSpace(user) == evtUser {
					isHave = true
					break
				}
			}
			isNotify = isHave
		}
	}

	title := p.buildTitle(evt)
	content := p.buildContent(evt, cfg)
	image := p.buildImage(ctx, evt, cfg)
	url := p.buildURL(evt, cfg)
	targets := ParseTargets(cfg.Targets)

	output := &pluginsdk.Output{
		IsNotify: isNotify,
		Title:    title,
		Content:  content,
		Image:    image,
		URL:      url,
		Targets:  targets,
		Meta: &pluginsdk.MetaData{
			Req:         input,
			PluginID:    p.ID(),
			ProcessedAt: time.Now().Format(time.RFC3339),
		},
	}
	logger.Debug("处理Emby事件完成", "title", output.Title, "isNotify", output.IsNotify)
	return output, nil
}
