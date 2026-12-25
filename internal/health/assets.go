package health

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	// ManagedAssetPrefix is the relative prefix stored in health settings
	// for user-selected background images and custom notification sounds.
	ManagedAssetPrefix = "assets/"
	// MaxAssetBytes bounds imported health background images and audio files (20 MiB).
	MaxAssetBytes = 20 << 20
)

func isUNCPath(p string) bool {
	trimmed := strings.TrimSpace(p)
	return strings.HasPrefix(trimmed, `\\`) || strings.HasPrefix(trimmed, `//`)
}

func isManagedAssetRef(ref string) bool {
	return strings.HasPrefix(strings.TrimSpace(ref), ManagedAssetPrefix)
}

func validManagedAssetName(name string, isImage bool) (string, bool) {
	dot := strings.LastIndexByte(name, '.')
	if dot != 32 {
		return "", false
	}
	for _, c := range name[:dot] {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return "", false
		}
	}
	if isImage {
		return AllowedImageContentType(name)
	}
	return AllowedAudioContentType(name)
}

func looksLikeImageHeader(data []byte, ext string) bool {
	switch ext {
	case ".png":
		return len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	case ".jpg", ".jpeg":
		return len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF
	case ".webp":
		return len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP"
	case ".bmp":
		return len(data) >= 2 && data[0] == 'B' && data[1] == 'M'
	default:
		return false
	}
}

func looksLikeAudioHeader(data []byte, ext string) bool {
	switch ext {
	case ".wav":
		return len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WAVE"
	case ".mp3":
		if len(data) >= 3 && string(data[:3]) == "ID3" {
			return true
		}
		return len(data) >= 2 && data[0] == 0xFF && (data[1]&0xE0) == 0xE0
	case ".ogg":
		return len(data) >= 4 && string(data[:4]) == "OggS"
	case ".m4a":
		return len(data) >= 8 && string(data[4:8]) == "ftyp"
	default:
		return false
	}
}

// ImportAssetFile validates a user-picked image or audio file (rejects UNC paths,
// non-regular files, oversized files, and mismatched magic bytes) and copies it
// into assetsDir under a random 128-bit hex filename with 0o600 permissions.
func ImportAssetFile(srcPath, assetsDir string, isImage bool) (string, error) {
	trimmed := strings.TrimSpace(srcPath)
	if trimmed == "" {
		return "", errors.New("未选择文件")
	}
	if isUNCPath(trimmed) {
		return "", ErrInvalidAssetType
	}
	ext := strings.ToLower(filepath.Ext(trimmed))
	if isImage {
		if _, ok := AllowedImageContentType(trimmed); !ok {
			return "", ErrInvalidAssetType
		}
	} else {
		if _, ok := AllowedAudioContentType(trimmed); !ok {
			return "", ErrInvalidAssetType
		}
	}
	info, err := os.Stat(trimmed)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > MaxAssetBytes {
		return "", ErrInvalidAssetType
	}
	f, err := os.Open(trimmed)
	if err != nil {
		return "", err
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, MaxAssetBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) == 0 || int64(len(data)) > MaxAssetBytes {
		return "", ErrInvalidAssetType
	}
	if isImage {
		if !looksLikeImageHeader(data, ext) {
			return "", ErrInvalidAssetType
		}
	} else {
		if !looksLikeAudioHeader(data, ext) {
			return "", ErrInvalidAssetType
		}
	}
	if strings.TrimSpace(assetsDir) == "" {
		return "", errors.New("健康资源目录未配置")
	}
	if err := os.MkdirAll(assetsDir, 0o700); err != nil {
		return "", fmt.Errorf("创建健康资源目录失败: %w", err)
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", fmt.Errorf("生成资源文件名失败: %w", err)
	}
	name := hex.EncodeToString(id[:]) + ext
	dst := filepath.Join(assetsDir, name)
	if err := os.WriteFile(dst, data, 0o600); err != nil {
		return "", fmt.Errorf("保存健康资源文件失败: %w", err)
	}
	return ManagedAssetPrefix + name, nil
}

// ResolveManagedAssetPath validates that ref strictly points to a managed file
// (<32hex>.<ext>) inside assetsDir and returns its absolute path and MIME type.
func ResolveManagedAssetPath(ref, assetsDir string, isImage bool) (absPath string, contentType string, ok bool) {
	trimmed := strings.TrimSpace(ref)
	if !strings.HasPrefix(trimmed, ManagedAssetPrefix) || strings.TrimSpace(assetsDir) == "" {
		return "", "", false
	}
	name := strings.TrimPrefix(trimmed, ManagedAssetPrefix)
	ct, valid := validManagedAssetName(name, isImage)
	if !valid {
		return "", "", false
	}
	candidate := filepath.Join(assetsDir, name)
	info, err := os.Stat(candidate)
	if err != nil || !info.Mode().IsRegular() {
		return "", "", false
	}
	return candidate, ct, true
}
