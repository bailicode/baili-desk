package ai

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bailicode/baili-desk/internal/config"
)

// newTestOpenAIClient 用 httptest 起一个假的 OpenAI 兼容端点，返回固定响应体。
// 不触网、不依赖任何真实密钥。
func newTestOpenAIClient(t *testing.T, body string) (Client, func()) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	cfg := config.AI{
		Protocol:   config.ProtocolOpenAI,
		BaseURL:    srv.URL,
		APIKey:     "test-key",
		Model:      "test-model",
		TimeoutSec: 5,
	}
	c, err := New(cfg)
	if err != nil {
		srv.Close()
		t.Fatalf("构造测试客户端失败: %v", err)
	}
	return c, srv.Close
}

func TestOpenAIChatReturnsContent(t *testing.T) {
	c, closeFn := newTestOpenAIClient(t, `{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"  介绍：一个测试仓库  "}}]}`)
	defer closeFn()

	got, err := c.Chat(context.Background(), []Message{{Role: "user", Content: "hi"}})
	if err != nil {
		t.Fatalf("正常响应不应报错: %v", err)
	}
	if got != "介绍：一个测试仓库" {
		t.Fatalf("返回内容不符: %q", got)
	}
}

// 回归：llama.cpp 加载的推理模型把正文留在 reasoning_content、content 为空。
// 旧实现会把空字符串当成成功，导致榜单写入空解读、按钮看起来「点了没用」。
func TestOpenAIChatRejectsReasoningOnlyResponse(t *testing.T) {
	c, closeFn := newTestOpenAIClient(t, `{"choices":[{"finish_reason":"length","message":{"role":"assistant","content":"","reasoning_content":"Thinking Process: ..."}}]}`)
	defer closeFn()

	_, err := c.Chat(context.Background(), []Message{{Role: "user", Content: "hi"}})
	if err == nil {
		t.Fatal("只返回推理过程、正文为空时应报错")
	}
	if !strings.Contains(err.Error(), "reasoning_content") || !strings.Contains(err.Error(), "length") {
		t.Fatalf("错误信息应包含可诊断线索，实际: %v", err)
	}
}

func TestOpenAIChatRejectsEmptyContent(t *testing.T) {
	c, closeFn := newTestOpenAIClient(t, `{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"   "}}]}`)
	defer closeFn()

	if _, err := c.Chat(context.Background(), []Message{{Role: "user", Content: "hi"}}); err == nil {
		t.Fatal("正文为空时应报错")
	}
}

func TestOpenAIChatRejectsNoChoices(t *testing.T) {
	c, closeFn := newTestOpenAIClient(t, `{"choices":[]}`)
	defer closeFn()

	if _, err := c.Chat(context.Background(), []Message{{Role: "user", Content: "hi"}}); err == nil {
		t.Fatal("没有候选结果时应报错")
	}
}

// 回归：超时错误要给出可读、可操作的中文提示，而不是裸的 context deadline exceeded。
func TestOpenAIChatTimeoutMessage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(300 * time.Millisecond) // 故意比 ctx 的 deadline 长
	}))
	defer srv.Close()

	cfg := config.AI{
		Protocol:   config.ProtocolOpenAI,
		BaseURL:    srv.URL,
		APIKey:     "test-key",
		Model:      "test-model",
		TimeoutSec: 5,
	}
	c, err := New(cfg)
	if err != nil {
		t.Fatalf("构造测试客户端失败: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err = c.Chat(ctx, []Message{{Role: "user", Content: "hi"}})
	if err == nil {
		t.Fatal("超时时应返回错误")
	}
	if !strings.Contains(err.Error(), "超时") || !strings.Contains(err.Error(), "设置") {
		t.Fatalf("超时错误应包含可操作提示，实际: %v", err)
	}
}

type emptyClient struct{}

func (emptyClient) Chat(context.Context, []Message) (string, error) { return "  ", nil }

// 回归：即使换了自定义 Client 实现，也不允许空解读被写入缓存。
func TestInterpretRepoRejectsEmptyText(t *testing.T) {
	_, err := InterpretRepo(context.Background(), emptyClient{}, "a/b", "", "", 0)
	if err == nil {
		t.Fatal("模型返回空内容时应报错")
	}
	if !strings.Contains(err.Error(), "空") {
		t.Fatalf("错误信息不可诊断: %v", err)
	}
}

// 回归：请求体不再携带 max_tokens / temperature。
// 这两个参数曾由配置项与硬编码注入，移除后既不覆盖服务端采样参数，
// 也不再给本地推理模型过长的生成预算。
func TestOpenAIChatOmitsMaxTokensAndTemperature(t *testing.T) {
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		gotBody = string(data)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"ok"}}]}`))
	}))
	defer srv.Close()

	c, err := New(config.AI{
		Protocol:   config.ProtocolOpenAI,
		BaseURL:    srv.URL,
		APIKey:     "test-key",
		Model:      "test-model",
		TimeoutSec: 5,
	})
	if err != nil {
		t.Fatalf("构造测试客户端失败: %v", err)
	}
	if _, err := c.Chat(context.Background(), []Message{{Role: "user", Content: "hi"}}); err != nil {
		t.Fatalf("请求不应失败: %v", err)
	}
	if strings.Contains(gotBody, "max_tokens") || strings.Contains(gotBody, "temperature") {
		t.Fatalf("请求体不应包含 max_tokens / temperature，实际: %s", gotBody)
	}
	if !strings.Contains(gotBody, `"model":"test-model"`) {
		t.Fatalf("请求体应保留 model 与 messages，实际: %s", gotBody)
	}
}

func TestGeminiChatUsesHeaderAndNeverLeaksKeyInError(t *testing.T) {
	const secret = "AIzaSySecretTestKey123456"
	var gotHeader, gotQuery, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("x-goog-api-key")
		gotQuery = r.URL.RawQuery
		gotPath = r.URL.EscapedPath()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"ok"}]}}]}`))
	}))
	c, err := New(config.AI{
		Protocol:   config.ProtocolGemini,
		BaseURL:    srv.URL,
		APIKey:     secret,
		Model:      "gemini-2.0-flash",
		TimeoutSec: 5,
	})
	if err != nil {
		srv.Close()
		t.Fatalf("构造 Gemini 客户端失败: %v", err)
	}
	got, err := c.Chat(context.Background(), []Message{{Role: "user", Content: "hi"}})
	srv.Close()
	if err != nil {
		t.Fatalf("Gemini 正常响应不应报错: %v", err)
	}
	if got != "ok" {
		t.Fatalf("返回不符: %q", got)
	}
	if gotHeader != secret {
		t.Fatalf("应通过 x-goog-api-key 请求头传密钥，实际 %q", gotHeader)
	}
	if strings.Contains(gotQuery, "key") || strings.Contains(gotQuery, secret) {
		t.Fatalf("URL query 不得携带 API Key，实际 %q", gotQuery)
	}
	if gotPath != "/v1beta/models/gemini-2.0-flash:generateContent" {
		t.Fatalf("unexpected path: %q", gotPath)
	}

	// 网络失败后报错不得包含任何密钥或查询串。
	_, err = c.Chat(context.Background(), []Message{{Role: "user", Content: "hi"}})
	if err == nil {
		t.Fatal("服务已关闭时应报错")
	}
	if strings.Contains(err.Error(), secret) {
		t.Fatalf("报错信息泄漏了 API Key: %v", err)
	}

	// 直接验证 sanitizeRequestError 会剥离 query 与 userinfo。
	sanitized := sanitizeRequestError(&url.Error{
		Op:  "Post",
		URL: "https://user:pass@example.com/v1?key=" + secret + "#frag",
		Err: errors.New("connection refused"),
	})
	if strings.Contains(sanitized.Error(), secret) || strings.Contains(sanitized.Error(), "pass") || strings.Contains(sanitized.Error(), "key=") {
		t.Fatalf("sanitizeRequestError 未完全脱敏: %v", sanitized)
	}
}

func TestAIClientsRefuseRedirects(t *testing.T) {
	var targetHits atomic.Int32
	attacker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		targetHits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer attacker.Close()

	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, attacker.URL+"/steal", http.StatusFound)
	}))
	defer redirector.Close()

	for _, proto := range []string{config.ProtocolOpenAI, config.ProtocolAnthropic, config.ProtocolGemini} {
		c, err := New(config.AI{
			Protocol:   proto,
			BaseURL:    redirector.URL,
			APIKey:     "sk-secret-redirect-test",
			Model:      "m",
			TimeoutSec: 5,
		})
		if err != nil {
			t.Fatalf("New(%s) failed: %v", proto, err)
		}
		_, err = c.Chat(context.Background(), []Message{{Role: "user", Content: "hi"}})
		if err == nil || !strings.Contains(err.Error(), "重定向") {
			t.Fatalf("%s 应拒绝跟随重定向，实际 err=%v", proto, err)
		}
	}
	if targetHits.Load() != 0 {
		t.Fatalf("重定向目标不应收到任何请求，实际收到 %d 次", targetHits.Load())
	}
}

func TestPostJSONRejectsOversizedResponse(t *testing.T) {
	orig := maxAIResponseBytes
	maxAIResponseBytes = 128
	t.Cleanup(func() { maxAIResponseBytes = orig })

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(strings.Repeat("a", 512)))
	}))
	defer srv.Close()

	_, err := postJSON(context.Background(), newAIHTTPClient(5*time.Second), srv.URL, nil, map[string]any{"x": 1})
	if err == nil || !strings.Contains(err.Error(), "超过上限") {
		t.Fatalf("超大响应体应被截断并报错，实际 err=%v", err)
	}
}
