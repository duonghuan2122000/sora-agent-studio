// Package crypto mã hoá/giải mã các giá trị nhạy cảm (api_key) tại rest bằng
// AES-256-GCM. Khoá mã hoá (master key) sinh ngẫu nhiên một lần, lưu trong file
// riêng (quyền 0600) tách biệt khỏi file SQLite, không commit/log ra ngoài.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const keySize = 32 // AES-256

// encPrefix đánh dấu một chuỗi đã được Encrypt — dùng để phân biệt với giá trị
// plaintext cũ (trước S-08) khi đọc ra, phục vụ migration một lần.
const encPrefix = "v1:"

// Cipher bọc một master key 32 byte để mã hoá/giải mã chuỗi bằng AES-256-GCM.
type Cipher struct {
	key []byte
}

// NewCipher tạo Cipher từ master key 32 byte.
func NewCipher(key []byte) (*Cipher, error) {
	if len(key) != keySize {
		return nil, fmt.Errorf("master key phải có %d byte, nhận %d", keySize, len(key))
	}
	return &Cipher{key: key}, nil
}

// LoadOrCreateMasterKey đọc master key từ keyPath; nếu file chưa tồn tại, sinh
// ngẫu nhiên 32 byte và ghi ra file đó với quyền 0600 (chỉ owner đọc/ghi).
func LoadOrCreateMasterKey(keyPath string) ([]byte, error) {
	if data, err := os.ReadFile(keyPath); err == nil {
		key, decErr := base64.StdEncoding.DecodeString(string(data))
		if decErr != nil || len(key) != keySize {
			return nil, fmt.Errorf("master key tại %q không hợp lệ: %w", keyPath, decErr)
		}
		return key, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("đọc master key %q: %w", keyPath, err)
	}

	key := make([]byte, keySize)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("sinh master key: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(keyPath), 0o700); err != nil {
		return nil, fmt.Errorf("tạo thư mục chứa master key: %w", err)
	}
	encoded := base64.StdEncoding.EncodeToString(key)
	if err := os.WriteFile(keyPath, []byte(encoded), 0o600); err != nil {
		return nil, fmt.Errorf("ghi master key %q: %w", keyPath, err)
	}
	return key, nil
}

// Encrypt mã hoá plaintext bằng AES-256-GCM, trả về "v1:" + base64(nonce||ciphertext).
// Chuỗi rỗng được giữ nguyên là rỗng (không mã hoá) để tránh tạo ciphertext thừa cho
// các kết nối chưa đặt api_key.
func (c *Cipher) Encrypt(plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}
	block, err := aes.NewCipher(c.key)
	if err != nil {
		return "", fmt.Errorf("tạo AES cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("tạo GCM: %w", err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("sinh nonce: %w", err)
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return encPrefix + base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt giải mã một chuỗi do Encrypt tạo ra. Nếu chuỗi không có prefix "v1:"
// (giá trị plaintext cũ từ trước S-08, hoặc rỗng), trả về nguyên văn — phục vụ
// đọc dữ liệu cũ trước khi được migration mã hoá lại.
func (c *Cipher) Decrypt(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	if len(value) < len(encPrefix) || value[:len(encPrefix)] != encPrefix {
		return value, nil
	}
	data, err := base64.StdEncoding.DecodeString(value[len(encPrefix):])
	if err != nil {
		return "", fmt.Errorf("decode ciphertext: %w", err)
	}
	block, err := aes.NewCipher(c.key)
	if err != nil {
		return "", fmt.Errorf("tạo AES cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("tạo GCM: %w", err)
	}
	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("ciphertext quá ngắn")
	}
	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("giải mã: %w", err)
	}
	return string(plaintext), nil
}

// IsEncrypted báo value đã ở dạng mã hoá (do Encrypt tạo ra) hay chưa — dùng để
// phân biệt api_key plaintext cũ khi migration.
func IsEncrypted(value string) bool {
	return len(value) >= len(encPrefix) && value[:len(encPrefix)] == encPrefix
}
