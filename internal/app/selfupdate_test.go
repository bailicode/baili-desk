package app

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/bailicode/baili-desk/internal/selfupdate"
	"github.com/bailicode/baili-desk/internal/store"
)

func TestAutoUpdateEnabledDefaultsTrueAndPersists(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "settings.db"), store.DefaultKeyProvider)
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	defer st.Close()

	a := &App{store: st, log: zerolog.Nop()}
	if !a.autoUpdateEnabled() {
		t.Fatal("未设置时应默认开启自动检查")
	}
	if err := a.saveAutoUpdateEnabled(false); err != nil {
		t.Fatalf("保存关闭状态失败: %v", err)
	}
	if a.autoUpdateEnabled() {
		t.Fatal("已关闭状态不应被读取为开启")
	}
}

func TestUpdateDownloadClientHasNoShortTimeout(t *testing.T) {
	c := newUpdateDownloadClient()
	if c.Timeout != 0 && c.Timeout < 5*time.Minute {
		t.Fatalf("下载客户端超时过短（可能截断大文件下载）: %v", c.Timeout)
	}
}

func TestProgressThrottlerCoalescesBursts(t *testing.T) {
	now := time.Unix(1000, 0)
	var emitted []selfupdate.Progress
	throttle := newProgressThrottler(150*time.Millisecond, func() time.Time { return now }, func(p selfupdate.Progress) {
		emitted = append(emitted, p)
	})

	const total = int64(1000 * 64 * 1024)
	for i := 1; i <= 1000; i++ {
		now = now.Add(time.Millisecond)
		dl := int64(i * 64 * 1024)
		throttle(selfupdate.Progress{
			DownloadedBytes: dl,
			TotalBytes:      total,
			Percent:         float64(dl) / float64(total) * 100,
		})
	}
	if len(emitted) > 10 {
		t.Fatalf("1000 次 1ms 进度回调应被节流合并至 <= 10 次，实际 %d 次", len(emitted))
	}
	if len(emitted) < 2 {
		t.Fatalf("至少应推送首包与完成包，实际 %d 次", len(emitted))
	}
	if last := emitted[len(emitted)-1]; last.DownloadedBytes != total || last.Percent != 100 {
		t.Fatalf("最后一次回调必须为 100%% 完成态，实际 %+v", last)
	}
}

func TestInstallUpdateReverifiesAndDeletesTamperedFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "BailiDesk-windows-amd64-Setup.exe")
	original := []byte("genuine-installer-bytes")
	sum := sha256.Sum256(original)
	expected := hex.EncodeToString(sum[:])

	if err := os.WriteFile(path, []byte("tampered-bytes"), 0o600); err != nil {
		t.Fatal(err)
	}

	a := &App{
		log: zerolog.Nop(),
		updateState: UpdateStatus{
			State:        selfupdate.StateDownloaded,
			AssetName:    "BailiDesk-windows-amd64-Setup.exe",
			DownloadPath: path,
		},
		updateVerifiedHash: expected,
	}
	res := a.InstallUpdate()
	if res.Started {
		t.Fatal("InstallUpdate must not start a tampered installer")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("tampered installer file must be deleted immediately on re-verify failure")
	}
	if a.GetUpdateStatus().State != selfupdate.StateError {
		t.Fatalf("expected StateError after tampered re-verify, got %q", a.GetUpdateStatus().State)
	}
}
