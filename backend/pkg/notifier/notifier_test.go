package notifier

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"unicode/utf8"

	"github.com/go-resty/resty/v2"
	"github.com/jianxcao/notify/backend/pkg/config"
	"github.com/jianxcao/notify/backend/pkg/logger"
)

func init() {
	logger.Init()
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func newMockHTTPClient(handler http.HandlerFunc) *http.Client {
	return &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			rec := httptest.NewRecorder()
			handler(rec, req)
			return rec.Result(), nil
		}),
	}
}

func TestTruncateUTF8BytesAndRunes(t *testing.T) {
	chinese := strings.Repeat("中文测试", 300) // 300 * 12 bytes = 3600 bytes
	truncated := truncateUTF8Bytes(chinese, 2048)
	if len(truncated) > 2048 {
		t.Fatalf("expected <= 2048 bytes, got %d", len(truncated))
	}
	if !utf8.ValidString(truncated) {
		t.Fatalf("truncated string is not valid UTF-8")
	}

	longRunes := strings.Repeat("字", 1100)
	truncRunes := truncateRunes(longRunes, 1024)
	if utf8.RuneCountInString(truncRunes) != 1024 {
		t.Fatalf("expected 1024 runes, got %d", utf8.RuneCountInString(truncRunes))
	}
}

func TestWechatWorkTokenCacheAndAutoRefresh(t *testing.T) {
	var tokenCalls atomic.Int32
	var failFirstSend atomic.Bool
	failFirstSend.Store(true)

	mockClient := newMockHTTPClient(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/cgi-bin/gettoken":
			n := tokenCalls.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"errcode":      0,
				"errmsg":       "ok",
				"access_token": "tok_" + string(rune('0'+n)),
				"expires_in":   7200,
			})
		case "/cgi-bin/message/send":
			if failFirstSend.CompareAndSwap(true, false) {
				// 模拟首次发送遇到 token 过期 (42001)
				_ = json.NewEncoder(w).Encode(map[string]any{
					"errcode": 42001,
					"errmsg":  "access_token expired",
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"errcode": 0,
				"errmsg":  "ok",
			})
		}
	})

	wn := NewWechatWorkNotifier(config.WechatWorkConfig{
		Enabled: true,
		CorpID:  "corp",
		AgentID: "100001",
		Secret:  "sec",
	})
	wn.client = resty.NewWithClient(mockClient)

	// 第一次发送：拉取 token (1) -> 发送返回 42001 -> 强制刷新 token (2) -> 重试发送成功
	if err := wn.Send(context.Background(), &NotificationMessage{Title: "T", Content: "C"}, []string{" u1 ", "u2"}); err != nil {
		t.Fatalf("first Send failed: %v", err)
	}
	if tokenCalls.Load() != 2 {
		t.Fatalf("expected 2 token calls after refresh retry, got %d", tokenCalls.Load())
	}

	// 后续 10 次并发发送应完全复用缓存的 token，不再请求 /gettoken
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := wn.Send(context.Background(), &NotificationMessage{Title: "T", Content: "C"}, nil); err != nil {
				t.Errorf("concurrent Send failed: %v", err)
			}
		}()
	}
	wg.Wait()

	if tokenCalls.Load() != 2 {
		t.Fatalf("expected cached token to avoid extra calls (still 2), got %d", tokenCalls.Load())
	}
}

func TestTelegramMultiChatIDAndMarkdownFallback(t *testing.T) {
	var receivedChats []string
	var mu sync.Mutex

	mockClient := newMockHTTPClient(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")

		// 模拟带未闭合下划线的消息在 Markdown 模式下被 Telegram 拒绝
		if body["parse_mode"] == "Markdown" {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok":          false,
				"error_code":  400,
				"description": "Bad Request: can't parse entities: Can't find end of the entity",
			})
			return
		}

		mu.Lock()
		receivedChats = append(receivedChats, body["chat_id"].(string))
		mu.Unlock()

		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
	})

	tg := &TelegramNotifier{
		config: config.TelegramConfig{
			Enabled:  true,
			BotToken: "tok",
			ChatID:   " -1001 , -1002 ",
		},
		client: resty.NewWithClient(mockClient),
	}

	err := tg.Send(context.Background(), &NotificationMessage{
		Title:   "file_name_with_underscore",
		Content: "unmatched *markdown_entity",
	}, nil)
	if err != nil {
		t.Fatalf("expected Telegram Markdown fallback to succeed, got: %v", err)
	}

	if len(receivedChats) != 2 || receivedChats[0] != "-1001" || receivedChats[1] != "-1002" {
		t.Fatalf("expected delivery to [-1001, -1002], got %v", receivedChats)
	}
}
