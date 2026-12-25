//go:build windows

package store

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	masterKeyFileDPAPI      = ".master.key.dpapi"
	cryptprotectUIForbidden = 0x1
)

var (
	modCrypt32             = windows.NewLazySystemDLL("crypt32.dll")
	procCryptProtectData   = modCrypt32.NewProc("CryptProtectData")
	procCryptUnprotectData = modCrypt32.NewProc("CryptUnprotectData")
	modKernel32Store       = windows.NewLazySystemDLL("kernel32.dll")
	procLocalFreeStore     = modKernel32Store.NewProc("LocalFree")
)

type dataBlob struct {
	cbData uint32
	pbData *byte
}

type localDPAPIKeyProvider struct {
	path string

	mu  sync.Mutex
	key []byte
}

// NewLocalKeyProvider returns a Windows DPAPI-backed KeyProvider that protects a
// random 32-byte per-install master key under the current Windows user account.
// It also exposes StaticKeyProvider as a fallback so legacy ciphertexts migrate transparently.
func NewLocalKeyProvider(dataDir string) KeyProvider {
	return &localDPAPIKeyProvider{
		path: filepath.Join(dataDir, masterKeyFileDPAPI),
	}
}

func (p *localDPAPIKeyProvider) DeriveKey() ([]byte, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.key) == 32 {
		out := make([]byte, 32)
		copy(out, p.key)
		return out, nil
	}

	if sealed, err := os.ReadFile(p.path); err == nil && len(sealed) > 0 {
		plain, err := dpapiUnprotect(sealed)
		if err != nil {
			return nil, fmt.Errorf("解封本机主密钥失败: %w", err)
		}
		if len(plain) != 32 {
			return nil, fmt.Errorf("本机主密钥长度非法: %d", len(plain))
		}
		p.key = plain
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
	sealed, err := dpapiProtect(plain)
	if err != nil {
		return nil, fmt.Errorf("DPAPI 保护本机主密钥失败: %w", err)
	}
	dir := filepath.Dir(p.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("创建密钥目录失败: %w", err)
	}
	tmp := p.path + ".tmp"
	if err := os.WriteFile(tmp, sealed, 0o600); err != nil {
		return nil, fmt.Errorf("写入本机主密钥失败: %w", err)
	}
	if err := os.Rename(tmp, p.path); err != nil {
		_ = os.Remove(p.path)
		if err2 := os.Rename(tmp, p.path); err2 != nil {
			_ = os.Remove(tmp)
			return nil, fmt.Errorf("保存本机主密钥失败: %w", err2)
		}
	}
	p.key = plain
	out := make([]byte, 32)
	copy(out, p.key)
	return out, nil
}

func (p *localDPAPIKeyProvider) FallbackKeys() ([][]byte, error) {
	legacy, err := StaticKeyProvider{}.DeriveKey()
	if err != nil {
		return nil, err
	}
	return [][]byte{legacy}, nil
}

func dpapiProtect(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("DPAPI input is empty")
	}
	in := dataBlob{cbData: uint32(len(data)), pbData: &data[0]}
	var out dataBlob
	r, _, callErr := procCryptProtectData.Call(
		uintptr(unsafe.Pointer(&in)),
		0,
		0,
		0,
		0,
		cryptprotectUIForbidden,
		uintptr(unsafe.Pointer(&out)),
	)
	if r == 0 {
		return nil, fmt.Errorf("CryptProtectData failed: %v", callErr)
	}
	defer func() {
		if out.pbData != nil {
			_, _, _ = procLocalFreeStore.Call(uintptr(unsafe.Pointer(out.pbData)))
		}
	}()
	res := make([]byte, out.cbData)
	copy(res, unsafe.Slice(out.pbData, out.cbData))
	return res, nil
}

func dpapiUnprotect(sealed []byte) ([]byte, error) {
	if len(sealed) == 0 {
		return nil, errors.New("DPAPI sealed blob is empty")
	}
	in := dataBlob{cbData: uint32(len(sealed)), pbData: &sealed[0]}
	var out dataBlob
	r, _, callErr := procCryptUnprotectData.Call(
		uintptr(unsafe.Pointer(&in)),
		0,
		0,
		0,
		0,
		cryptprotectUIForbidden,
		uintptr(unsafe.Pointer(&out)),
	)
	if r == 0 {
		return nil, fmt.Errorf("CryptUnprotectData failed: %v", callErr)
	}
	defer func() {
		if out.pbData != nil {
			_, _, _ = procLocalFreeStore.Call(uintptr(unsafe.Pointer(out.pbData)))
		}
	}()
	res := make([]byte, out.cbData)
	copy(res, unsafe.Slice(out.pbData, out.cbData))
	return res, nil
}
