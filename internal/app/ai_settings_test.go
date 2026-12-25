package app

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/bailicode/baili-desk/internal/ai"
	"github.com/bailicode/baili-desk/internal/config"
	"github.com/bailicode/baili-desk/internal/store"
)

func newAITestApp(t *testing.T) (*App, *store.Store) {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "test.db"), nil)
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	cfg := config.Default()
	cfg.ConfigFilePath = filepath.Join(dir, "config.yaml")
	return &App{cfg: cfg, store: st, log: zerolog.Nop()}, st
}

// 回归：旧版单档 AI 记录（settings 表无 candidates、secrets 表只有 ai.apiKey）
// 升级后必须自动变成一个候选，用户无需重新配置。
func TestLegacyAISettingsBecomeSingleCandidate(t *testing.T) {
	a, st := newAITestApp(t)
	if err := st.PutSetting(store.SettingAI,
		`{"enabled":true,"protocol":"openai","baseURL":"http://127.0.0.1:8008/v1","model":"local-ai","timeoutSec":180}`); err != nil {
		t.Fatalf("写入旧格式设置失败: %v", err)
	}
	if err := st.PutSecret(store.SecretAIKey, "legacy-key"); err != nil {
		t.Fatalf("写入旧格式密钥失败: %v", err)
	}

	s := a.getAISettings()
	if len(s.Candidates) != 1 {
		t.Fatalf("旧记录应迁移为一个候选，实际: %d", len(s.Candidates))
	}
	c := s.Candidates[0]
	if c.Model != "local-ai" || c.BaseURL != "http://127.0.0.1:8008/v1" || c.APIKey != "legacy-key" {
		t.Fatalf("旧字段还原不正确: %+v", c)
	}
	if s.TimeoutSec != 180 || !s.Enabled {
		t.Fatalf("全局字段还原不正确: %+v", s)
	}
	if got := a.currentAIConfig(); got.APIKey != "legacy-key" || got.Model != "local-ai" {
		t.Fatalf("currentAIConfig 应镜像首项候选: %+v", got)
	}
	if len(a.aiEndpoints(s)) != 1 {
		t.Fatal("应展开为一个端点")
	}
}

// 回归：多候选密钥必须整体加密存 secrets 表，settings 表不能出现任何明文密钥。
func TestSaveSettingsPersistsAllCandidateKeysEncrypted(t *testing.T) {
	a, st := newAITestApp(t)
	settings := AppSettings{
		AI: AISettings{
			Enabled:    true,
			TimeoutSec: 90,
			Candidates: []AICandidate{
				{Name: "账号A", Protocol: "openai", BaseURL: "https://api.a/v1", APIKey: "key-alpha", Model: "m-a"},
				{Name: "账号B", Protocol: "openai", BaseURL: "https://api.b/v1", APIKey: "key-beta", Model: "m-b"},
			},
		},
		AutoRefreshMinutes: 0,
	}
	if err := a.SaveSettings(settings); err != nil {
		t.Fatalf("保存设置失败: %v", err)
	}

	blob, ok, err := st.GetSetting(store.SettingAI)
	if err != nil || !ok {
		t.Fatalf("读取设置失败: ok=%v err=%v", ok, err)
	}
	if strings.Contains(blob, "key-alpha") || strings.Contains(blob, "key-beta") {
		t.Fatalf("settings 表不应出现明文密钥: %s", blob)
	}
	var saved aiSettingsStored
	if err := json.Unmarshal([]byte(blob), &saved); err != nil {
		t.Fatalf("解析落库设置失败: %v", err)
	}
	if len(saved.Candidates) != 2 || saved.Candidates[1].Model != "m-b" {
		t.Fatalf("候选列表未正确落库: %+v", saved)
	}

	keysJSON, ok, err := st.GetSecret(store.SecretAIKeys)
	if err != nil || !ok {
		t.Fatalf("读取多档密钥失败: ok=%v err=%v", ok, err)
	}
	var keys []string
	if err := json.Unmarshal([]byte(keysJSON), &keys); err != nil {
		t.Fatalf("解密后的密钥不是 JSON 数组: %v", err)
	}
	if len(keys) != 2 || keys[0] != "key-alpha" || keys[1] != "key-beta" {
		t.Fatalf("密钥顺序与候选不一致: %+v", keys)
	}
	if _, ok, _ := st.GetSecret(store.SecretAIKey); ok {
		t.Fatal("旧版单密钥记录应被清理，避免回退读到过期值")
	}

	got := a.getAISettings()
	if len(got.Candidates) != 2 || got.Candidates[1].APIKey != "key-beta" {
		t.Fatalf("读回配置不正确: %+v", got)
	}

	status := a.GetAIModelStatus()
	if len(status) != 2 {
		t.Fatalf("状态列表长度应与候选一致，实际: %d", len(status))
	}
	for _, s := range status {
		if !s.Available {
			t.Fatalf("新建 Router 的候选应全部可用: %+v", s)
		}
	}
}

// 回归：业务入口（单条解读 / 批量补全等）拿到的应是轮询客户端，
// 无需各自改动即可获得限速失败转移能力。
func TestAIClientReturnsRouter(t *testing.T) {
	a, _ := newAITestApp(t)
	if err := a.saveAIToStore(AISettings{
		Enabled: true, TimeoutSec: 60,
		Candidates: []AICandidate{
			{Protocol: "openai", BaseURL: "https://a/v1", APIKey: "k1", Model: "m1"},
			{Protocol: "openai", BaseURL: "https://b/v1", APIKey: "k2", Model: "m2"},
		},
	}); err != nil {
		t.Fatalf("保存配置失败: %v", err)
	}
	client, err := a.aiClient()
	if err != nil {
		t.Fatalf("构造客户端失败: %v", err)
	}
	r, ok := client.(*ai.Router)
	if !ok {
		t.Fatalf("aiClient 应返回 *ai.Router，实际: %T", client)
	}
	if len(r.Status()) != 2 {
		t.Fatalf("两个候选都应进入轮询，实际: %d", len(r.Status()))
	}
}

// 配置变化（含密钥）必须重建 Router，使冷却状态清空、用户可立刻重试。
func TestEnsureAIRouterRebuildsWhenConfigChanges(t *testing.T) {
	a, _ := newAITestApp(t)
	s := AISettings{
		Enabled: true, TimeoutSec: 60,
		Candidates: []AICandidate{{Protocol: "openai", BaseURL: "https://a/v1", APIKey: "k1", Model: "m1"}},
	}
	if err := a.saveAIToStore(s); err != nil {
		t.Fatalf("保存配置失败: %v", err)
	}
	first, err := a.ensureAIRouter()
	if err != nil {
		t.Fatalf("构建 Router 失败: %v", err)
	}
	again, err := a.ensureAIRouter()
	if err != nil || first != again {
		t.Fatal("配置未变化时应复用同一 Router，以保留冷却状态")
	}

	s.Candidates[0].APIKey = "k2"
	if err := a.saveAIToStore(s); err != nil {
		t.Fatalf("更新配置失败: %v", err)
	}
	third, err := a.ensureAIRouter()
	if err != nil || third == first {
		t.Fatal("配置变化后应重建 Router")
	}
}

// 测试失败的退避序列：2/4/8/16/32 分钟，之后封顶 32。
func TestAITestBackoffMinutes(t *testing.T) {
	cases := map[int]int{0: 0, 1: 2, 2: 4, 3: 8, 4: 16, 5: 32, 6: 32, 12: 32}
	for failures, want := range cases {
		if got := aiTestBackoffMinutes(failures); got != want {
			t.Fatalf("第 %d 次失败应冻结 %d 分钟，实际 %d", failures, want, got)
		}
	}
}

// 连续失败逐次加长冻结；一旦测试成功立即清零解冻。
func TestNoteAITestResultBackoffAndReset(t *testing.T) {
	a, _ := newAITestApp(t)
	want := []int{2, 4, 8, 16, 32}
	for i, minutes := range want {
		a.noteAITestResult(0, false, "TLS handshake timeout")
		b, ok := a.aiTestBackoff[0]
		if !ok || b.failures != i+1 {
			t.Fatalf("第 %d 次失败后应记录连续失败次数 %d，实际: %+v", i+1, i+1, b)
		}
		d := time.Until(b.until)
		if d <= time.Duration(minutes-1)*time.Minute || d > time.Duration(minutes)*time.Minute {
			t.Fatalf("第 %d 次失败应冻结约 %d 分钟，实际 %v", i+1, minutes, d)
		}
	}
	a.noteAITestResult(0, true, "连接正常")
	if _, ok := a.aiTestBackoff[0]; ok {
		t.Fatal("测试成功后应清零退避次数并解冻")
	}
}

// 设置页「当前可用 X/N」必须反映测试失败冻结，且另一候选仍可用。
func TestNoteAITestResultFreezesModelStatus(t *testing.T) {
	a, _ := newAITestApp(t)
	if err := a.saveAIToStore(AISettings{
		Enabled: true, TimeoutSec: 60,
		Candidates: []AICandidate{
			{Protocol: "openai", BaseURL: "https://a/v1", APIKey: "k1", Model: "m1"},
			{Protocol: "openai", BaseURL: "https://b/v1", APIKey: "k2", Model: "m2"},
		},
	}); err != nil {
		t.Fatalf("保存配置失败: %v", err)
	}

	a.noteAITestResult(0, false, "boom")
	status := a.GetAIModelStatus()
	if len(status) != 2 || status[0].Available || !status[1].Available {
		t.Fatalf("失败候选应冻结、另一候选应可用，实际: %+v", status)
	}
	if !strings.Contains(status[0].Reason, "测试连接失败") {
		t.Fatalf("冻结原因应可见，实际: %q", status[0].Reason)
	}

	a.noteAITestResult(0, true, "ok")
	status = a.GetAIModelStatus()
	if !status[0].Available {
		t.Fatalf("测试成功后应恢复可用，实际: %+v", status[0])
	}
}

// 手动清除冷却必须同时解除测试失败冻结。
func TestClearAICooldownsClearsTestBackoff(t *testing.T) {
	a, _ := newAITestApp(t)
	a.noteAITestResult(0, false, "boom")
	if len(a.aiTestBackoff) != 1 {
		t.Fatal("失败后应记录退避状态")
	}
	a.ClearAICooldowns()
	if len(a.aiTestBackoff) != 0 {
		t.Fatal("清除冷却后应清空测试退避状态")
	}
}

func TestAIFingerprintDeterministicSensitiveAndOpaque(t *testing.T) {
	const secretKey = "sk-fp-secret-abcdef"
	makeSettings := func(timeout int, key, model string) (AISettings, []ai.Endpoint) {
		s := AISettings{
			Enabled:    true,
			TimeoutSec: timeout,
			Candidates: []AICandidate{
				{Name: "主模型", Protocol: "openai", BaseURL: "https://api.example/v1", APIKey: key, Model: model},
			},
		}
		a := &App{cfg: config.Default()}
		return s, a.aiEndpoints(s)
	}

	s1, e1 := makeSettings(60, secretKey, "m1")
	s2, e2 := makeSettings(60, secretKey, "m1")
	fp1 := aiFingerprint(s1, e1)
	fp2 := aiFingerprint(s2, e2)
	if fp1 == "" || fp1 != fp2 {
		t.Fatalf("相同配置应得到相同指纹，实际 fp1=%q fp2=%q", fp1, fp2)
	}
	if strings.Contains(fp1, secretKey) {
		t.Fatalf("指纹不应包含明文密钥: %q", fp1)
	}

	sKey, eKey := makeSettings(60, "sk-fp-secret-other", "m1")
	if aiFingerprint(sKey, eKey) == fp1 {
		t.Fatal("变更 APIKey 应产生不同指纹")
	}
	sModel, eModel := makeSettings(60, secretKey, "m2")
	if aiFingerprint(sModel, eModel) == fp1 {
		t.Fatal("变更 Model 应产生不同指纹")
	}
	sTimeout, eTimeout := makeSettings(120, secretKey, "m1")
	if aiFingerprint(sTimeout, eTimeout) == fp1 {
		t.Fatal("变更 TimeoutSec 应产生不同指纹")
	}
}

func TestGetSettingsMasksKeysAndSaveResolvesReordered(t *testing.T) {
	a, _ := newAITestApp(t)
	if err := a.SaveSettings(AppSettings{
		AI: AISettings{
			Enabled:    true,
			TimeoutSec: 60,
			Candidates: []AICandidate{
				{Name: "A", Protocol: "openai", BaseURL: "https://a/v1", APIKey: "sk-alpha-1111", Model: "m1"},
				{Name: "B", Protocol: "openai", BaseURL: "https://b/v1", APIKey: "sk-bravo-1111", Model: "m2"}, // same suffix collision check
			},
		},
	}); err != nil {
		t.Fatalf("SaveSettings failed: %v", err)
	}

	got := a.GetSettings()
	if len(got.AI.Candidates) != 2 {
		t.Fatalf("expected 2 candidates, got %d", len(got.AI.Candidates))
	}
	if strings.Contains(got.AI.Candidates[0].APIKey, "sk-alpha") || strings.Contains(got.AI.Candidates[1].APIKey, "sk-bravo") {
		t.Fatalf("GetSettings must never expose plaintext API keys: %+v", got.AI.Candidates)
	}
	if got.AI.Candidates[0].APIKey == got.AI.Candidates[1].APIKey {
		t.Fatalf("distinct keys sharing same suffix must get unique masked tokens: %+v", got.AI.Candidates)
	}

	// Reorder candidates using masked tokens and save — real keys must swap cleanly.
	reordered := got
	reordered.AI.Candidates[0], reordered.AI.Candidates[1] = reordered.AI.Candidates[1], reordered.AI.Candidates[0]
	if err := a.SaveSettings(reordered); err != nil {
		t.Fatalf("SaveSettings with reordered masked tokens failed: %v", err)
	}
	raw := a.getAISettings()
	if raw.Candidates[0].APIKey != "sk-bravo-1111" || raw.Candidates[1].APIKey != "sk-alpha-1111" {
		t.Fatalf("expected real keys swapped intact, got %+v", raw.Candidates)
	}

	// Partial/corrupted bullet mask must be rejected (copy slice so reordered stays clean).
	bad := reordered
	bad.AI.Candidates = append([]AICandidate(nil), reordered.AI.Candidates...)
	bad.AI.Candidates[0].APIKey = "••••modified"
	if err := a.SaveSettings(bad); err == nil {
		t.Fatal("SaveSettings must reject corrupted/partial masked API key")
	}

	// TestAICandidate must resolve masked keys without erroring on mask prefix.
	res, err := a.TestAICandidate(0, reordered)
	if err != nil {
		t.Fatalf("TestAICandidate error: %v", err)
	}
	if strings.Contains(res.Message, "请清空原掩码") {
		t.Fatalf("TestAICandidate should have resolved masked token, got: %q", res.Message)
	}
}
