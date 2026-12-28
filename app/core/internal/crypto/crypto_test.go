package crypto

import (
	"path/filepath"
	"testing"
)

func newTestCipher(t *testing.T) *Cipher {
	t.Helper()
	key, err := LoadOrCreateMasterKey(filepath.Join(t.TempDir(), "master.key"))
	if err != nil {
		t.Fatalf("tạo master key: %v", err)
	}
	c, err := NewCipher(key)
	if err != nil {
		t.Fatalf("tạo cipher: %v", err)
	}
	return c
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	c := newTestCipher(t)

	plaintext := "sk-super-secret-key"
	encrypted, err := c.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	if encrypted == plaintext {
		t.Fatalf("ciphertext trùng plaintext")
	}
	if !IsEncrypted(encrypted) {
		t.Fatalf("expected IsEncrypted(encrypted) == true")
	}

	decrypted, err := c.Decrypt(encrypted)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	if decrypted != plaintext {
		t.Fatalf("round-trip mismatch: got %q, want %q", decrypted, plaintext)
	}
}

func TestEncryptEmptyStringStaysEmpty(t *testing.T) {
	c := newTestCipher(t)

	encrypted, err := c.Encrypt("")
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	if encrypted != "" {
		t.Fatalf("expected empty ciphertext for empty plaintext, got %q", encrypted)
	}
}

func TestDecryptLegacyPlaintextPassthrough(t *testing.T) {
	c := newTestCipher(t)

	legacy := "sk-legacy-plaintext"
	if IsEncrypted(legacy) {
		t.Fatalf("legacy plaintext không nên được coi là đã mã hoá")
	}

	decrypted, err := c.Decrypt(legacy)
	if err != nil {
		t.Fatalf("decrypt legacy: %v", err)
	}
	if decrypted != legacy {
		t.Fatalf("expected legacy plaintext passthrough, got %q", decrypted)
	}
}

func TestLoadOrCreateMasterKeyPersists(t *testing.T) {
	keyPath := filepath.Join(t.TempDir(), "master.key")

	key1, err := LoadOrCreateMasterKey(keyPath)
	if err != nil {
		t.Fatalf("lần 1: %v", err)
	}
	key2, err := LoadOrCreateMasterKey(keyPath)
	if err != nil {
		t.Fatalf("lần 2: %v", err)
	}
	if string(key1) != string(key2) {
		t.Fatalf("master key không ổn định giữa 2 lần đọc")
	}
}
