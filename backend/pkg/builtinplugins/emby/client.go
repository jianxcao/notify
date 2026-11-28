package emby

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/jianxcao/notify/backend/pkg/logger"
)

var EmbyHTTPClient = &http.Client{
	Timeout: 10 * time.Second,
}

type Emby struct {
	apiKey  string
	host    string
	baseURL string
}

func NewEmby(host, apiKey string) *Emby {
	host = strings.TrimSpace(host)
	host = strings.TrimSuffix(host, "/")
	return &Emby{
		apiKey:  apiKey,
		host:    host,
		baseURL: getBaseURL(host),
	}
}

func getBaseURL(host string) string {
	if strings.TrimSpace(host) == "" {
		return ""
	}
	base := strings.TrimSpace(host)
	base = strings.TrimSuffix(base, "/")
	if !strings.HasSuffix(base, "/emby") {
		base += "/emby"
	}
	return base
}

func (e *Emby) FetchEmbyRemoteImageURL(ctx context.Context, itemID, imageType string) (string, error) {
	if e.host == "" {
		return "", fmt.Errorf("emby_base_url 不能为空")
	}
	parsed, err := url.Parse(e.baseURL)
	if err != nil {
		return "", fmt.Errorf("无效的 emby_base_url: %w", err)
	}
	parsed.Path = path.Join(parsed.Path, "/Items/"+itemID+"/RemoteImages")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return "", err
	}
	trimmedKey := strings.TrimSpace(e.apiKey)
	q := req.URL.Query()
	q.Set("api_key", trimmedKey)
	req.URL.RawQuery = q.Encode()
	req.Header.Set("X-Emby-Token", trimmedKey)

	resp, err := EmbyHTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("emby http %d: %s", resp.StatusCode, string(body))
	}

	var data embyRemoteImagesResp
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", err
	}
	logger.Debug("emby远程图片", "data", data)
	if len(data.Images) > 0 {
		for _, img := range data.Images {
			if img.Type == imageType && strings.TrimSpace(img.URL) != "" {
				return img.URL, nil
			}
		}
		return strings.TrimSpace(data.Images[0].URL), nil
	}
	return "", nil
}

type embyRemoteImagesResp struct {
	Images []struct {
		ProviderName string `json:"ProviderName"`
		Type         string `json:"Type"`
		URL          string `json:"Url"`
	} `json:"Images"`
}
