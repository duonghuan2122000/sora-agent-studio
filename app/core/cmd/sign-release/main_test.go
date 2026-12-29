package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"
)

func TestKyVaXacThuc(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}

	content := []byte("noi dung binary mau")
	digest := sha256.Sum256(content)
	sig := ed25519.Sign(priv, digest[:])

	if !ed25519.Verify(pub, digest[:], sig) {
		t.Fatal("chữ ký hợp lệ nhưng Verify() trả false")
	}
}

func TestXacThucThatBaiKhiBiSua(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}

	original := sha256.Sum256([]byte("binary goc"))
	sig := ed25519.Sign(priv, original[:])

	tampered := sha256.Sum256([]byte("binary da bi sua"))
	if ed25519.Verify(pub, tampered[:], sig) {
		t.Fatal("digest bị sửa nhưng Verify() vẫn trả true")
	}
}

func TestSignFileTaoFileSig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "binary")
	if err := os.WriteFile(path, []byte("du lieu binary"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	_, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	digest := sha256.Sum256(data)
	sig := ed25519.Sign(priv, digest[:])
	if err := os.WriteFile(path+".sig", sig, 0o644); err != nil {
		t.Fatalf("WriteFile .sig: %v", err)
	}

	got, err := os.ReadFile(path + ".sig")
	if err != nil {
		t.Fatalf("ReadFile .sig: %v", err)
	}
	if len(got) != ed25519.SignatureSize {
		t.Fatalf("len(sig) = %d, muốn %d", len(got), ed25519.SignatureSize)
	}
}
