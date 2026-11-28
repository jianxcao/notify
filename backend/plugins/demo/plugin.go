package main

import (
	"context"
	pluginsdk "demo-plugin/internal"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"
)

var baseLogger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
	Level:     slog.LevelDebug,
	AddSource: true,
}))
var logger = baseLogger.WithGroup("demo")

// DemoPlugin 演示插件
type DemoPlugin struct{}

func (p *DemoPlugin) ID() string      { return "demo" }
func (p *DemoPlugin) Name() string    { return "Demo Plugin" }
func (p *DemoPlugin) Version() string { return "1.0.0" }
func (p *DemoPlugin) Desc() string    { return "演示插件，展示如何处理通知数据并转换为标准格式" }

func (p *DemoPlugin) DefaultSettings() map[string]any {
	return map[string]any{
		"prefix":        "Demo",
		"add_timestamp": true,
		"default_image": "https://example.com/demo.png",
		"debug":         false,
	}
}

func (p *DemoPlugin) Process(ctx context.Context, input map[string]any, settings map[string]any) (*pluginsdk.Output, error) {
	logger.Info("开始处理通知数据")

	prefix := "Demo"
	if s, ok := settings["prefix"].(string); ok && strings.TrimSpace(s) != "" {
		prefix = strings.TrimSpace(s)
	}

	title, ok := input["title"].(string)
	if !ok || title == "" {
		title = prefix
	} else {
		title = fmt.Sprintf("%s: %s", prefix, title)
	}

	content, ok := input["content"].(string)
	if !ok {
		content = "Demo"
	}
	if addTS, ok := settings["add_timestamp"].(bool); ok && addTS {
		content = fmt.Sprintf("%s\n时间: %s", content, time.Now().Format("2006-01-02 15:04:05"))
	}

	image, _ := input["image"].(string)
	if image == "" {
		if defImg, ok := settings["default_image"].(string); ok {
			image = defImg
		}
	}
	url, _ := input["url"].(string)

	logger.Debug("提取数据", "title", title, "content", content, "image", image, "url", url)

	var targets []string
	switch rawTargets := input["targets"].(type) {
	case string:
		if strings.TrimSpace(rawTargets) != "" {
			for _, part := range strings.Split(rawTargets, ",") {
				if trimmed := strings.TrimSpace(part); trimmed != "" {
					targets = append(targets, trimmed)
				}
			}
		}
	case []string:
		for _, part := range rawTargets {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				targets = append(targets, trimmed)
			}
		}
	case []any:
		for _, item := range rawTargets {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				targets = append(targets, strings.TrimSpace(s))
			}
		}
	}

	output := &pluginsdk.Output{
		IsNotify: true,
		Title:    title,
		Content:  content,
		Image:    image,
		URL:      url,
		Targets:  targets,
		Meta: &pluginsdk.MetaData{
			Req:         input,
			PluginID:    p.ID(),
			ProcessedAt: time.Now().Format(time.RFC3339),
			Extra: map[string]any{
				"settings": settings,
			},
		},
	}

	logger.Info("通知数据处理完成", "title", output.Title, "targetsCount", len(output.Targets))
	return output, nil
}

func NewPlugin() (pluginsdk.Plugin, error) {
	return &DemoPlugin{}, nil
}

func main() {}
