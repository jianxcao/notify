package emby

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jianxcao/notify/backend/pkg/logger"
)

// PickExternalURL 按优先顺序从 ExternalUrls 中挑选第一个可用链接
func PickExternalURL(urls []ExternalURL, prefer []string) string {
	if len(urls) == 0 {
		return ""
	}
	nameToURL := map[string]string{}
	for _, u := range urls {
		nameToURL[u.Name] = u.URL
	}
	for _, name := range prefer {
		if v, ok := nameToURL[name]; ok && strings.TrimSpace(v) != "" {
			return v
		}
	}
	for _, u := range urls {
		if strings.TrimSpace(u.URL) != "" {
			return u.URL
		}
	}
	return ""
}

// ParseTargets 将 targets 设置解析为字符串数组
func ParseTargets(v any) []string {
	switch t := v.(type) {
	case string:
		s := strings.TrimSpace(t)
		if s == "" {
			return nil
		}
		parts := strings.Split(s, ",")
		res := make([]string, 0, len(parts))
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p != "" {
				res = append(res, p)
			}
		}
		return res
	case []string:
		return t
	case []any:
		res := make([]string, 0, len(t))
		for _, x := range t {
			if s, ok := x.(string); ok && strings.TrimSpace(s) != "" {
				res = append(res, strings.TrimSpace(s))
			}
		}
		return res
	default:
		return nil
	}
}

func (p *EmbyPlugin) buildTitle(evt EmbyEvent) string {
	var sb strings.Builder
	if evt.User != nil && strings.TrimSpace(evt.User.Name) != "" {
		sb.WriteString(evt.User.Name)
		sb.WriteString(" ")
	}
	switch evt.Event {
	case "playback.start":
		sb.WriteString("开始播放 ")
	case "playback.pause":
		sb.WriteString("暂停播放 ")
	case "playback.unpause":
		sb.WriteString("继续播放 ")
	case "playback.stop":
		sb.WriteString("停止播放 ")
	case "library.new":
		sb.WriteString("新增媒体  ")
	case "library.updated":
		sb.WriteString("更新媒体 ")
	case "library.deleted":
		sb.WriteString("删除媒体 ")
	case "system.notificationtest":
		sb.WriteString("测试媒体 ")
	default:
		sb.WriteString(evt.Title)
		sb.WriteString(" ")
	}
	sb.WriteString(p.buildEpisodeInfo(evt))
	return strings.TrimSpace(sb.String())
}

func (p *EmbyPlugin) buildEpisodeInfo(evt EmbyEvent) string {
	var sb strings.Builder
	switch evt.Item.Type {
	case "Episode", "Series", "Season":
		sb.WriteString("📺 剧集:")
		item := evt.Item
		if item.SeriesName != "" && item.IndexNumber > 0 && item.ParentIndexNumber > 0 {
			sb.WriteString(fmt.Sprintf("%s 第%d季 第%d集", item.SeriesName, item.ParentIndexNumber, item.IndexNumber))
		} else if item.SeriesName != "" {
			sb.WriteString(item.SeriesName)
			if item.SeasonName != "" {
				sb.WriteString(" ")
				sb.WriteString(item.SeasonName)
			}
			if item.Name != "" {
				sb.WriteString(" ")
				sb.WriteString(item.Name)
			}
		} else if item.Name != "" {
			sb.WriteString(item.Name)
		}
		sb.WriteString("\n")
	case "Audio":
		sb.WriteString("🎧 音频: ")
		sb.WriteString(evt.Item.Album)
		sb.WriteString("\n")
	case "Movie":
		sb.WriteString("🎬 电影: ")
		sb.WriteString(evt.Item.Name)
		if evt.Item.ProductionYear > 0 {
			sb.WriteString(fmt.Sprintf(" (%d)", evt.Item.ProductionYear))
		}
		sb.WriteString("\n")
	}
	return strings.TrimSpace(sb.String())
}

func (p *EmbyPlugin) buildTypeInfo(evt EmbyEvent) string {
	var sb strings.Builder
	switch evt.Item.Type {
	case "Episode", "Series", "Season":
		sb.WriteString("电视剧")
	case "Movie":
		sb.WriteString("电影")
	case "Audio":
		sb.WriteString("音频")
	}
	return strings.TrimSpace(sb.String())
}

func (p *EmbyPlugin) buildContent(evt EmbyEvent, settings Settings) string {
	if !(strings.HasPrefix(evt.Event, "playback") || strings.HasPrefix(evt.Event, "library")) {
		return ""
	}
	var b strings.Builder
	if settings.IsShowTime && strings.TrimSpace(evt.Date) != "" {
		if t, err := time.Parse(time.RFC3339Nano, evt.Date); err == nil {
			b.WriteString("📅 时间: ")
			b.WriteString(t.Local().Format("2006-01-02 15:04:05"))
			b.WriteString("\n")
		}
	}

	if settings.IsShowUser && evt.User != nil && strings.TrimSpace(evt.User.Name) != "" {
		b.WriteString("👤 用户: ")
		b.WriteString(evt.User.Name)
		b.WriteString("\n")
	}

	if evt.Session != nil {
		dev := strings.TrimSpace(evt.Session.DeviceName)
		cli := strings.TrimSpace(evt.Session.Client)
		if settings.IsShowDevice && dev != "" && cli != "" {
			b.WriteString("📱 设备: ")
			b.WriteString(dev)
			b.WriteString(" (")
			b.WriteString(cli)
			b.WriteString(")\n")
		} else if settings.IsShowDevice && dev != "" {
			b.WriteString("📱 设备: ")
			b.WriteString(dev)
			b.WriteString("\n")
		}
		if settings.IsShowIP && strings.TrimSpace(evt.Session.RemoteEndPoint) != "" {
			b.WriteString("🌐 IP: ")
			b.WriteString(evt.Session.RemoteEndPoint)
			b.WriteString("\n")
		}
	}

	if settings.IsShowProgress {
		if evt.PlaybackInfo != nil && evt.Item.RunTimeTicks > 0 && evt.PlaybackInfo.PositionTicks >= 0 {
			pct := float64(evt.PlaybackInfo.PositionTicks) / float64(evt.Item.RunTimeTicks) * 100
			b.WriteString("⏱️ 播放进度: ")
			b.WriteString(fmt.Sprintf("%.1f%%", pct))
			b.WriteString("\n")
		} else if evt.TranscodingInfo != nil {
			b.WriteString("⏱️ 播放进度: ")
			b.WriteString(fmt.Sprintf("%.1f%%", evt.TranscodingInfo.CompletionPercentage))
			b.WriteString("\n")
		}
	}

	if settings.IsShowSeason {
		if ep := p.buildEpisodeInfo(evt); ep != "" {
			b.WriteString(ep)
			b.WriteString("\n")
		}
	}

	if settings.IsShowType {
		if tp := p.buildTypeInfo(evt); tp != "" {
			b.WriteString("🎯 类型: ")
			b.WriteString(tp)
			b.WriteString("\n")
		}
	}

	if settings.IsShowYear && evt.Item.ProductionYear > 0 {
		b.WriteString("🗓️ 年份: ")
		b.WriteString(fmt.Sprintf("%d", evt.Item.ProductionYear))
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String())
}

func (p *EmbyPlugin) buildImage(ctx context.Context, evt EmbyEvent, settings Settings) string {
	if !(strings.HasPrefix(evt.Event, "playback") || strings.HasPrefix(evt.Event, "library")) {
		return ""
	}
	id := strings.TrimSpace(evt.Item.ID)
	if id == "" {
		return ""
	}
	imageSource := strings.ToLower(strings.TrimSpace(settings.ImageSource))
	if imageSource == "remote" {
		embyClient := NewEmby(settings.EmbyBaseURL, settings.EmbyAPIKey)
		logger.Info("获取Emby远程图片", "id", id)
		image, err := embyClient.FetchEmbyRemoteImageURL(ctx, id, "Backdrop")
		if err == nil && image != "" {
			return image
		}
		logger.Warn("获取Emby远程图片失败，将尝试回退本地图片地址", "error", err)
	}
	base := strings.TrimRight(settings.EmbyBaseURL, "/")
	if base == "" {
		return ""
	}
	if len(evt.Item.BackdropImageTags) > 0 {
		tag := strings.TrimSpace(evt.Item.BackdropImageTags[0])
		if tag != "" {
			return fmt.Sprintf("%s/Items/%s/Images/Backdrop/0?tag=%s&quality=90", base, id, tag)
		}
	}
	if evt.Item.ImageTags != nil {
		if primary, ok := evt.Item.ImageTags["Primary"]; ok && strings.TrimSpace(primary) != "" {
			return fmt.Sprintf("%s/Items/%s/Images/Primary?tag=%s&quality=90", base, id, primary)
		}
	}
	return ""
}

func (p *EmbyPlugin) buildURL(evt EmbyEvent, settings Settings) string {
	prefer := settings.PreferURLNames
	if len(prefer) == 0 {
		prefer = []string{"MovieDb", "IMDb", "Trakt"}
	}
	if strings.ToLower(strings.TrimSpace(settings.LinkSource)) == "emby" {
		base := strings.TrimRight(strings.TrimSpace(settings.EmbyBaseURL), "/")
		itemID := strings.TrimSpace(evt.Item.ID)
		if base != "" && itemID != "" {
			return fmt.Sprintf("%s/web/index.html#!/item?id=%s", base, itemID)
		}
	}
	return PickExternalURL(evt.Item.ExternalUrls, prefer)
}
