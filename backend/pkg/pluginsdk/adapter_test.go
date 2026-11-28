package pluginsdk

import (
	"context"
	"errors"
	"testing"
)

type foreignMeta struct {
	Req         map[string]any
	PluginID    string
	ProcessedAt string
	Extra       map[string]any
}

type foreignOutputValueMeta struct {
	Title    string
	Content  string
	Image    string
	URL      string
	Targets  []string
	IsNotify bool
	Meta     foreignMeta // 值类型而非指针，验证反射不会因 IsNil 崩溃
}

type mockForeignPlugin struct {
	returnErr error
}

func (p *mockForeignPlugin) ID() string      { return "mock" }
func (p *mockForeignPlugin) Name() string    { return "Mock" }
func (p *mockForeignPlugin) Version() string { return "1.0.0" }
func (p *mockForeignPlugin) Desc() string    { return "desc" }
func (p *mockForeignPlugin) DefaultSettings() map[string]any {
	return map[string]any{"k": "v"}
}
func (p *mockForeignPlugin) Process(ctx context.Context, input map[string]any, settings map[string]any) (*foreignOutputValueMeta, error) {
	out := &foreignOutputValueMeta{
		Title:    "T",
		Content:  "C",
		Targets:  []string{"u1"},
		IsNotify: true,
		Meta: foreignMeta{
			PluginID: "mock",
			Req:      input,
		},
	}
	return out, p.returnErr
}

func TestWrapPluginValueMetaAndErrorHandling(t *testing.T) {
	wrapped, err := WrapPlugin(&mockForeignPlugin{})
	if err != nil {
		t.Fatalf("WrapPlugin failed: %v", err)
	}

	out, err := wrapped.Process(context.Background(), map[string]any{"a": 1}, nil)
	if err != nil {
		t.Fatalf("Process failed: %v", err)
	}
	if !out.IsNotify || out.Title != "T" || out.Meta == nil || out.Meta.PluginID != "mock" {
		t.Fatalf("unexpected output: %+v", out)
	}

	// 返回错误时应优先返回 error
	wrappedErr, err := WrapPlugin(&mockForeignPlugin{returnErr: errors.New("boom")})
	if err != nil {
		t.Fatalf("WrapPlugin failed: %v", err)
	}
	if _, err := wrappedErr.Process(context.Background(), nil, nil); err == nil || err.Error() != "boom" {
		t.Fatalf("expected boom error, got %v", err)
	}
}
