// Package embedding sinh và lưu embedding cho từng chunk nội dung .md (A-03):
// gọi API embedding qua kết nối model đã cấu hình (làn S), lưu kết quả vào bảng
// chunks/embeddings, gắn với file gốc.
package embedding

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"sora-agent-studio/core/pkg/types"
)

// requestTimeout là thời gian chờ tối đa khi gọi API embedding.
const requestTimeout = 30 * time.Second

// Repository bọc *sql.DB để lưu chunk và embedding.
type Repository struct {
	db     *sql.DB
	client *http.Client
}

// New tạo Repository từ db đã mở và migrate.
func New(db *sql.DB) *Repository {
	return &Repository{db: db, client: &http.Client{Timeout: requestTimeout}}
}

// SaveChunks lưu danh sách chunk (từ analysis.ChunkMarkdown) gắn với fileID, trả về id
// vừa tạo theo đúng thứ tự tương ứng với chunks đầu vào.
func (r *Repository) SaveChunks(fileID int64, headings, contents []string) ([]int64, error) {
	if len(headings) != len(contents) {
		return nil, errors.New("headings và contents phải cùng độ dài")
	}

	ids := make([]int64, len(contents))
	for i, content := range contents {
		res, err := r.db.Exec(
			`INSERT INTO chunks (file_id, chunk_index, heading, content) VALUES (?, ?, ?, ?)`,
			fileID, i, headings[i], content,
		)
		if err != nil {
			return nil, fmt.Errorf("lưu chunk %d của file %d: %w", i, fileID, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return nil, fmt.Errorf("lấy id chunk vừa lưu: %w", err)
		}
		ids[i] = id
	}
	return ids, nil
}

// HasChunks trả về true nếu fileID đã có ít nhất 1 chunk được lưu (dùng để tránh
// chunk+embed lại một file lớn đã phân tích trước đó, A-05).
func (r *Repository) HasChunks(fileID int64) (bool, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM chunks WHERE file_id = ?`, fileID).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("đếm chunk của file %d: %w", fileID, err)
	}
	return count > 0, nil
}

// embeddingRequest là body gửi tới POST {baseUrl}/embeddings (chuẩn OpenAI-compatible).
type embeddingRequest struct {
	Model string   `json:"model"`
	Input []string `json:"input"`
}

// embeddingResponse decode response /embeddings.
type embeddingResponse struct {
	Data []struct {
		Index     int       `json:"index"`
		Embedding []float64 `json:"embedding"`
	} `json:"data"`
}

// FetchEmbeddings gọi POST {conn.BaseURL}/embeddings với texts, trả về vector embedding
// theo đúng thứ tự của texts (map lại theo field index trong response).
func (r *Repository) FetchEmbeddings(conn types.ModelConnection, modelID string, texts []string) ([][]float64, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(conn.BaseURL), "/")
	if baseURL == "" {
		return nil, errors.New("base URL không được để trống")
	}

	body, err := json.Marshal(embeddingRequest{Model: modelID, Input: texts})
	if err != nil {
		return nil, fmt.Errorf("dựng request embedding: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, baseURL+"/embeddings", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("base URL không hợp lệ: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if conn.APIKey != "" {
		if conn.AuthHeader == "x-api-key" {
			req.Header.Set("x-api-key", conn.APIKey)
		} else {
			req.Header.Set("Authorization", "Bearer "+conn.APIKey)
		}
	}

	resp, err := r.client.Do(req)
	if err != nil {
		if netErr, ok := err.(interface{ Timeout() bool }); ok && netErr.Timeout() {
			return nil, fmt.Errorf("hết thời gian chờ kết nối tới %s", baseURL)
		}
		return nil, fmt.Errorf("không kết nối được: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("server embedding trả về lỗi %d", resp.StatusCode)
	}

	var parsed embeddingResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("không đọc được response /embeddings (JSON không hợp lệ): %w", err)
	}

	vectors := make([][]float64, len(texts))
	for _, d := range parsed.Data {
		if d.Index < 0 || d.Index >= len(vectors) {
			continue
		}
		vectors[d.Index] = d.Embedding
	}
	return vectors, nil
}

// GenerateAndSave gọi FetchEmbeddings cho texts, lưu/ghi đè vector vào bảng embeddings
// gắn với từng chunkID tương ứng (cùng thứ tự với texts).
func (r *Repository) GenerateAndSave(conn types.ModelConnection, modelID string, chunkIDs []int64, texts []string) error {
	if len(chunkIDs) != len(texts) {
		return errors.New("chunkIDs và texts phải cùng độ dài")
	}

	vectors, err := r.FetchEmbeddings(conn, modelID, texts)
	if err != nil {
		return err
	}

	for i, vector := range vectors {
		if vector == nil {
			return fmt.Errorf("không nhận được embedding cho chunk %d", chunkIDs[i])
		}
		encoded, err := json.Marshal(vector)
		if err != nil {
			return fmt.Errorf("encode vector chunk %d: %w", chunkIDs[i], err)
		}
		_, err = r.db.Exec(
			`INSERT INTO embeddings (chunk_id, model_id, vector) VALUES (?, ?, ?)
			 ON CONFLICT(chunk_id) DO UPDATE SET model_id = excluded.model_id, vector = excluded.vector, created_at = datetime('now')`,
			chunkIDs[i], modelID, string(encoded),
		)
		if err != nil {
			return fmt.Errorf("lưu embedding chunk %d: %w", chunkIDs[i], err)
		}
	}
	return nil
}
