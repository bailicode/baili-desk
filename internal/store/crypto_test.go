package store

import (
	"bytes"
	"path/filepath"
	"testing"
)

func TestSealOpenRoundTrip(t *testing.T) {
	key, err := StaticKeyProvider{}.DeriveKey()
	if err != nil {
		t.Fatalf("派生密钥失败: %v", err)
	}
	if len(key) != 32 {
		t.Fatalf("期望 32 字节密钥，实际 %d", len(key))
	}

	plaintext := []byte("sk-or-v1-d3adbeefcafe1234567890supersecretkey")
	ct, nonce, err := Seal(key, plaintext)
	if err != nil {
		t.Fatalf("加密失败: %v", err)
	}

	// nonce 必须 12 字节，且密文长度应大于明文（含 GCM tag）
	if len(nonce) != 12 {
		t.Fatalf("nonce 长度应为 12，实际 %d", len(nonce))
	}
	if len(ct) <= len(plaintext) {
		t.Fatalf("密文长度应大于明文（含 GCM 标签）")
	}

	got, err := decrypt(key, ct, nonce)
	if err != nil {
		t.Fatalf("解密失败: %v", err)
	}
	if !bytes.Equal(got, plaintext) {
		t.Fatalf("解密结果不一致：期望 %q，实际 %q", plaintext, got)
	}
}

func TestOpenWrongKeyFails(t *testing.T) {
	key, _ := StaticKeyProvider{}.DeriveKey()
	other, _ := StaticKeyProvider{Secret: "a-different-secret-material"}.DeriveKey()

	ct, nonce, err := Seal(key, []byte("hello"))
	if err != nil {
		t.Fatalf("加密失败: %v", err)
	}
	if _, err := decrypt(other, ct, nonce); err == nil {
		t.Fatal("使用错误密钥应能解密失败，但未报错")
	}
}

func TestOpenTamperedCiphertextFails(t *testing.T) {
	key, _ := StaticKeyProvider{}.DeriveKey()
	ct, nonce, err := Seal(key, []byte("hello world"))
	if err != nil {
		t.Fatalf("加密失败: %v", err)
	}
	// 篡改最后一个字节
	ct[len(ct)-1] ^= 0xFF
	if _, err := decrypt(key, ct, nonce); err == nil {
		t.Fatal("篡改密文后应解密失败，但未报错")
	}
}

func TestStaticKeyDeterministic(t *testing.T) {
	k1, _ := StaticKeyProvider{}.DeriveKey()
	k2, _ := StaticKeyProvider{}.DeriveKey()
	if !bytes.Equal(k1, k2) {
		t.Fatal("静态密钥派生必须可重复，否则旧密文无法解密")
	}
}

func TestLocalKeyProviderMigrationAndAADBinding(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "wb.db")

	// 1. Write legacy secret using StaticKeyProvider and nil AAD.
	legacyStore, err := Open(dbPath, StaticKeyProvider{})
	if err != nil {
		t.Fatalf("open legacy store: %v", err)
	}
	legacyKey, err := StaticKeyProvider{}.DeriveKey()
	if err != nil {
		t.Fatal(err)
	}
	ct, nonce, err := SealWithAAD(legacyKey, []byte("legacy-secret-value"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := legacyStore.DB().Exec(
		"INSERT INTO secrets(name, ciphertext, nonce, updated_at) VALUES(?, ?, ?, datetime('now'))",
		"ai.apiKeys", ct, nonce,
	); err != nil {
		t.Fatal(err)
	}
	_ = legacyStore.Close()

	// 2. Reopen with NewLocalKeyProvider: must decrypt and transparently re-seal under new key + AAD.
	kp := NewLocalKeyProvider(dir)
	st, err := Open(dbPath, kp)
	if err != nil {
		t.Fatalf("open upgraded store: %v", err)
	}
	defer st.Close()

	got, ok, err := st.GetSecret("ai.apiKeys")
	if err != nil || !ok || got != "legacy-secret-value" {
		t.Fatalf("expected transparent migration to return legacy secret, got ok=%v val=%q err=%v", ok, got, err)
	}

	// Verify row is now sealed under new key + AAD (cannot be decrypted with legacy key or wrong secret name).
	var newCT, newNonce []byte
	if err := st.DB().QueryRow("SELECT ciphertext, nonce FROM secrets WHERE name = 'ai.apiKeys'").Scan(&newCT, &newNonce); err != nil {
		t.Fatal(err)
	}
	if _, err := decryptWithAAD(legacyKey, newCT, newNonce, nil); err == nil {
		t.Fatal("migrated secret must no longer decrypt under legacy StaticKeyProvider")
	}

	// 3. Cross-secret substitution must fail due to GCM AAD binding to secret name.
	if _, err := st.DB().Exec(
		"INSERT INTO secrets(name, ciphertext, nonce, updated_at) VALUES(?, ?, ?, datetime('now'))",
		"other.secret", newCT, newNonce,
	); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := st.GetSecret("other.secret"); err == nil || ok {
		t.Fatalf("cross-secret ciphertext substitution must fail AAD check, got ok=%v err=%v", ok, err)
	}
}
