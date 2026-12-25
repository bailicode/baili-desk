//go:build !windows

package store

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const masterKeyFileUnix = ".master.key"

type localFileKeyProvider struct {
	path string

	mu  sync.Mutex
	key []byte
}

// NewLocalKeyProvider returns a pure-Go (zero-CGO) per-install random 32-byte key
// provider stored at dataDir/.master.key with 0o600 permissions inside a 0o700 dir.
// It also exposes StaticKeyProvider as a fallback so legacy ciphertexts migrate transparently.
func NewLocalKeyProvider(dataDir string) KeyProvider {
	return &localFileKeyProvider{
		path: filepath.Join(dataDir, masterKeyFileUnix),
	}
}

func (p *localFileKeyProvider) DeriveKey() ([]byte, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.key) == 32 {
		out := make([]byte, 32)
		copy(out, p.key)
		return out, nil
	}

	if raw, err := os.ReadFile(p.path); err == nil && len(raw) > 0 {
		decoded, decErr := hex.DecodeString(strings.TrimSpace(string(raw)))
		if decErr != nil || len(decoded) != 32 {
			return nil, fmt.Errorf("本机主密钥文件格式非法")
		}
		_ = os.Chmod(p.path, 0o600)
		p.key = decoded
		out := make([]byte, 32)
		copy(out, p.key)
		return out, nil
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("读取本机主密钥失败: %w", err)
	}

	plain := make([]byte, 32)
	if _, err := rand.Read(plain); err != nil {
		return nil, fmt.Errorf("生成本机主密钥失败: %w", err)
	}
	dir := filepath.Dir(p.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("创建密钥目录失败: %w", err)
	}
	_ = os.Chmod(dir, 0o700)
	tmp := p.path + ".tmp"
	if err := os.WriteFile(tmp, []byte(hex.EncodeToString(plain)), 0o600); err != nil {
		return nil, fmt.Errorf("写入本机主密钥失败: %w", err)
	}
	if err := os.Rename(tmp, p.path); err != nil {
		_ = os.Remove(tmp)
		return nil, fmt.Errorf("保存本机主密钥失败: %w", err)
	}
	p.key = plain
	out := make([]byte, 32)
	copy(out, p.key)
	return out, nil
}

func (p *localFileKeyProvider) FallbackKeys() ([][]byte, error) {
	legacy, err := StaticKeyProvider{}.DeriveKey()
	if err != nil {
		return nil, err
	}
	return [][]byte{legacy}, nil
}
