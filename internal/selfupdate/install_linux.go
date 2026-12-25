//go:build linux

package selfupdate

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

const (
	maxArchiveEntries    = 2000
	maxArchiveFileBytes  = 512 << 20
	maxArchiveTotalBytes = 1 << 30
)

// install Linux：安全解压 tar.gz，替换当前二进制并拉起新进程。
// 当前安装位置不可写时不提权，保留解压目录供用户手动替换。
func install(_ context.Context, req InstallRequest) (InstallResult, error) {
	if !strings.HasSuffix(strings.ToLower(req.DownloadPath), ".tar.gz") {
		return InstallResult{}, fmt.Errorf("Linux 更新包必须是 .tar.gz 归档")
	}
	rootName := strings.TrimSuffix(filepath.Base(req.DownloadPath), ".tar.gz")
	extractDir := filepath.Join(req.UpdatesDir, rootName)
	_ = os.RemoveAll(extractDir)
	if err := os.MkdirAll(extractDir, 0o700); err != nil {
		return InstallResult{}, fmt.Errorf("创建解压目录失败: %w", err)
	}
	if err := extractArchive(req.DownloadPath, extractDir); err != nil {
		_ = os.RemoveAll(extractDir)
		return InstallResult{}, err
	}
	newBinary := filepath.Join(extractDir, rootName, "BailiDesk")
	if st, err := os.Stat(newBinary); err != nil || st.IsDir() {
		return InstallResult{}, fmt.Errorf("归档中缺少可执行文件 %s", rootName+"/BailiDesk")
	}

	target, err := filepath.Abs(req.ExecutablePath)
	if err != nil || target == "" {
		return InstallResult{}, fmt.Errorf("无法确定当前可执行文件路径")
	}
	if !dirWritable(filepath.Dir(target)) {
		return InstallResult{
			ManualInstall: true,
			Path:          extractDir,
			Message:       "当前安装目录不可写，新版本已解压到更新目录，请手动替换可执行文件。",
		}, nil
	}

	backup := target + ".old"
	_ = os.Remove(backup)
	if err := os.Rename(target, backup); err != nil {
		return InstallResult{}, fmt.Errorf("备份当前程序失败: %w", err)
	}
	if err := copyExecutable(newBinary, target); err != nil {
		_ = os.Remove(target)
		_ = os.Rename(backup, target)
		return InstallResult{}, err
	}
	_ = os.Remove(backup)

	cmd := exec.Command(target)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return InstallResult{}, fmt.Errorf("启动新版本失败: %w", err)
	}
	_ = cmd.Process.Release()
	return InstallResult{
		Started:    true,
		Restarting: true,
		Message:    "新版本已安装，正在重新打开应用。",
	}, nil
}

// extractArchive 把归档安全解压到 destDir：拒绝绝对路径、上级目录跳转与非普通文件。
func extractArchive(archive, destDir string) error {
	cleanDest, err := filepath.Abs(destDir)
	if err != nil {
		return fmt.Errorf("解析解压目录失败: %w", err)
	}
	destPrefix := cleanDest
	if !strings.HasSuffix(destPrefix, string(filepath.Separator)) {
		destPrefix += string(filepath.Separator)
	}

	f, err := os.Open(archive)
	if err != nil {
		return fmt.Errorf("打开更新归档失败: %w", err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("解压更新归档失败: %w", err)
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	entryCount := 0
	var totalBytes int64
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("读取更新归档失败: %w", err)
		}
		entryCount++
		if entryCount > maxArchiveEntries {
			return fmt.Errorf("更新归档条目数超出安全上限（%d）", maxArchiveEntries)
		}
		name := filepath.Clean(header.Name)
		if !filepath.IsLocal(name) {
			return fmt.Errorf("更新归档包含非法路径: %s", header.Name)
		}
		if name == "." {
			return fmt.Errorf("更新归档包含非法路径: %s", header.Name)
		}
		target := filepath.Join(cleanDest, name)
		if !strings.HasPrefix(target, destPrefix) {
			return fmt.Errorf("更新归档路径越界: %s", header.Name)
		}
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o700); err != nil {
				return fmt.Errorf("创建归档目录失败: %w", err)
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
				return fmt.Errorf("创建归档文件目录失败: %w", err)
			}
			remaining := maxArchiveTotalBytes - totalBytes
			if remaining <= 0 {
				return fmt.Errorf("更新归档解压总大小超出安全上限（%d 字节）", maxArchiveTotalBytes)
			}
			limit := int64(maxArchiveFileBytes)
			if remaining < limit {
				limit = remaining
			}
			written, err := writeArchiveFile(target, tr, header.FileInfo().Mode(), limit)
			if err != nil {
				return err
			}
			totalBytes += written
		default:
			// 链接、设备节点等在发布包中不需要，直接拒绝以缩小攻击面。
			return fmt.Errorf("更新归档包含不支持的文件类型: %s", header.Name)
		}
	}
	return nil
}

func writeArchiveFile(path string, src io.Reader, mode os.FileMode, limit int64) (int64, error) {
	safePerm := mode.Perm() & 0o755
	out, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, safePerm)
	if err != nil {
		return 0, fmt.Errorf("写入归档文件失败: %w", err)
	}
	n, err := io.Copy(out, io.LimitReader(src, limit+1))
	if err != nil {
		_ = out.Close()
		_ = os.Remove(path)
		return 0, fmt.Errorf("解压归档文件失败: %w", err)
	}
	if n > limit {
		_ = out.Close()
		_ = os.Remove(path)
		return 0, fmt.Errorf("归档文件体积超出安全上限（%d 字节）", limit)
	}
	if err := out.Close(); err != nil {
		return 0, err
	}
	return n, nil
}

func copyExecutable(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("打开新版本程序失败: %w", err)
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return fmt.Errorf("写入新版本程序失败: %w", err)
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return fmt.Errorf("复制新版本程序失败: %w", err)
	}
	if err := out.Close(); err != nil {
		return fmt.Errorf("关闭新版本程序失败: %w", err)
	}
	return os.Chmod(dst, 0o755)
}

func dirWritable(dir string) bool {
	f, err := os.CreateTemp(dir, ".BailiDesk-write-test-")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}
