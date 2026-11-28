package emby

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jianxcao/notify/backend/pkg/logger"
)

func init() {
	logger.Init()
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestEmbyPluginProcessWithRemoteImageAndUserFilter(t *testing.T) {
	origClient := EmbyHTTPClient
	EmbyHTTPClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			rec := httptest.NewRecorder()
			rec.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(rec).Encode(map[string]any{
				"Images": []map[string]any{
					{"ProviderName": "TheMovieDb", "Type": "Primary", "Url": "https://img.example.com/primary.jpg"},
					{"ProviderName": "TheMovieDb", "Type": "Backdrop", "Url": "https://img.example.com/backdrop.jpg"},
				},
			})
			return rec.Result(), nil
		}),
	}
	defer func() {
		EmbyHTTPClient = origClient
	}()

	rawBytes, err := os.ReadFile("testdata/tv.json")
	if err != nil {
		t.Fatalf("read testdata/tv.json: %v", err)
	}
	var input map[string]any
	if err := json.Unmarshal(rawBytes, &input); err != nil {
		t.Fatalf("unmarshal tv.json: %v", err)
	}
	input["Event"] = "playback.pause"

	p := &EmbyPlugin{}
	settings := p.DefaultSettings()
	settings["emby_base_url"] = "http://emby.local:8096"
	settings["emby_api_key"] = "test_key"
	settings["image_source"] = "remote"
	settings["notify_emby_users"] = " other_user , admin "

	out, err := p.Process(context.Background(), input, settings)
	if err != nil {
		t.Fatalf("Process failed: %v", err)
	}
	if !out.IsNotify {
		t.Fatalf("expected IsNotify=true when user matches trimmed list")
	}
	if !strings.Contains(out.Title, "暂停播放") {
		t.Fatalf("expected title to contain '暂停播放', got %q", out.Title)
	}
	if out.Image != "https://img.example.com/backdrop.jpg" {
		t.Fatalf("expected remote backdrop URL, got %q", out.Image)
	}

	// 不匹配的用户不应触发通知
	settings["notify_emby_users"] = "someone_else"
	out2, err := p.Process(context.Background(), input, settings)
	if err != nil {
		t.Fatalf("Process failed: %v", err)
	}
	if out2.IsNotify {
		t.Fatalf("expected IsNotify=false for non-matching user")
	}
}
