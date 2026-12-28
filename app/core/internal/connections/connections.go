// Package connections quản lý CRUD bảng model_connections: danh sách kết nối
// tới các model provider (base URL, api key, model mặc định, header xác thực)
// và việc chọn đúng một kết nối mặc định tại một thời điểm.
package connections

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"sora-agent-studio/core/pkg/types"
)

// testHTTPTimeout là thời gian chờ tối đa khi gọi thử kết nối (TestConnection).
const testHTTPTimeout = 5 * time.Second

// ErrNotFound trả về khi thao tác trên một id không tồn tại.
var ErrNotFound = errors.New("không tìm thấy kết nối")

// Repository bọc *sql.DB để thao tác CRUD bảng model_connections.
type Repository struct {
	db *sql.DB
}

// New tạo Repository từ db đã mở và migrate.
func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// List trả về toàn bộ kết nối, sắp xếp theo id tăng dần.
func (r *Repository) List() ([]types.ModelConnection, error) {
	rows, err := r.db.Query(`
		SELECT id, name, base_url, api_key, default_model_id, auth_header, is_default
		FROM model_connections
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("truy vấn model_connections: %w", err)
	}
	defer func() { _ = rows.Close() }()

	result := make([]types.ModelConnection, 0)
	for rows.Next() {
		var c types.ModelConnection
		var isDefault int
		if err := rows.Scan(&c.ID, &c.Name, &c.BaseURL, &c.APIKey, &c.DefaultModelID, &c.AuthHeader, &isDefault); err != nil {
			return nil, fmt.Errorf("scan model_connections: %w", err)
		}
		c.IsDefault = isDefault != 0
		result = append(result, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("đọc model_connections: %w", err)
	}
	return result, nil
}

// Save tạo mới (khi conn.ID == 0) hoặc cập nhật (khi conn.ID != 0) một kết nối.
// Nếu conn.IsDefault == true, mọi kết nối khác bị bỏ cờ mặc định trong cùng transaction
// để đảm bảo chỉ 1 kết nối là mặc định tại một thời điểm. Trả về kết nối đã lưu (có ID).
func (r *Repository) Save(conn types.ModelConnection) (types.ModelConnection, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return types.ModelConnection{}, fmt.Errorf("mở transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if conn.IsDefault {
		if _, err := tx.Exec(`UPDATE model_connections SET is_default = 0 WHERE is_default = 1 AND id != ?`, conn.ID); err != nil {
			return types.ModelConnection{}, fmt.Errorf("bỏ cờ mặc định cũ: %w", err)
		}
	}

	isDefault := 0
	if conn.IsDefault {
		isDefault = 1
	}

	if conn.ID == 0 {
		res, err := tx.Exec(`
			INSERT INTO model_connections (name, base_url, api_key, default_model_id, auth_header, is_default, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, datetime('now'))
		`, conn.Name, conn.BaseURL, conn.APIKey, conn.DefaultModelID, conn.AuthHeader, isDefault)
		if err != nil {
			return types.ModelConnection{}, fmt.Errorf("thêm kết nối: %w", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return types.ModelConnection{}, fmt.Errorf("lấy id kết nối vừa thêm: %w", err)
		}
		conn.ID = id
	} else {
		res, err := tx.Exec(`
			UPDATE model_connections
			SET name = ?, base_url = ?, api_key = ?, default_model_id = ?, auth_header = ?, is_default = ?, updated_at = datetime('now')
			WHERE id = ?
		`, conn.Name, conn.BaseURL, conn.APIKey, conn.DefaultModelID, conn.AuthHeader, isDefault, conn.ID)
		if err != nil {
			return types.ModelConnection{}, fmt.Errorf("cập nhật kết nối %d: %w", conn.ID, err)
		}
		if n, err := res.RowsAffected(); err == nil && n == 0 {
			return types.ModelConnection{}, ErrNotFound
		}
	}

	if err := tx.Commit(); err != nil {
		return types.ModelConnection{}, fmt.Errorf("commit lưu kết nối: %w", err)
	}

	return conn, nil
}

// Delete xoá kết nối theo id. Trả về ErrNotFound nếu id không tồn tại.
func (r *Repository) Delete(id int64) error {
	res, err := r.db.Exec(`DELETE FROM model_connections WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("xoá kết nối %d: %w", id, err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

// TestConnection gọi thử 1 request nhẹ (GET {baseUrl}/models) tới conn (từ form data hoặc
// bản ghi đã lưu) để kiểm tra kết nối sống. Không trả error Go cho lỗi mạng/HTTP — mọi lỗi
// kết nối được gói vào ConnectionTestResult.Message để FE hiển thị trực tiếp.
func (r *Repository) TestConnection(conn types.ModelConnection) types.ConnectionTestResult {
	return testConnectionWithClient(conn, &http.Client{Timeout: testHTTPTimeout})
}

// buildModelsRequest dựng request GET {baseUrl}/models kèm header xác thực của conn, dùng
// chung giữa TestConnection và ListRemoteModels. Trả error nếu baseUrl rỗng/không hợp lệ.
func buildModelsRequest(conn types.ModelConnection) (*http.Request, string, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(conn.BaseURL), "/")
	if baseURL == "" {
		return nil, baseURL, errors.New("Base URL không được để trống")
	}

	req, err := http.NewRequest(http.MethodGet, baseURL+"/models", nil)
	if err != nil {
		return nil, baseURL, fmt.Errorf("Base URL không hợp lệ: %w", err)
	}
	if conn.APIKey != "" {
		if conn.AuthHeader == "x-api-key" {
			req.Header.Set("x-api-key", conn.APIKey)
		} else {
			req.Header.Set("Authorization", "Bearer "+conn.APIKey)
		}
	}
	return req, baseURL, nil
}

func testConnectionWithClient(conn types.ModelConnection, client *http.Client) types.ConnectionTestResult {
	req, baseURL, err := buildModelsRequest(conn)
	if err != nil {
		return types.ConnectionTestResult{Message: err.Error()}
	}

	resp, err := client.Do(req)
	if err != nil {
		if netErr, ok := err.(interface{ Timeout() bool }); ok && netErr.Timeout() {
			return types.ConnectionTestResult{Message: "Hết thời gian chờ kết nối tới " + baseURL}
		}
		return types.ConnectionTestResult{Message: "Không kết nối được: " + err.Error()}
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return types.ConnectionTestResult{OK: true, Message: "Kết nối thành công"}
	}
	return types.ConnectionTestResult{Message: fmt.Sprintf("Server trả về lỗi %d", resp.StatusCode)}
}

// remoteModelsResponse decode được cả 2 dạng response /models: chuẩn OpenAI (data[].id)
// và dạng tối giản kiểu Ollama (models[].name).
type remoteModelsResponse struct {
	Data []struct {
		ID string `json:"id"`
	} `json:"data"`
	Models []struct {
		Name string `json:"name"`
	} `json:"models"`
}

// ListRemoteModels gọi GET {baseUrl}/models của conn (form data hoặc bản ghi đã lưu) và map
// kết quả vào danh sách model khả dụng, DisplayName mặc định = ID.
func (r *Repository) ListRemoteModels(conn types.ModelConnection) ([]types.RemoteModel, error) {
	return listRemoteModelsWithClient(conn, &http.Client{Timeout: testHTTPTimeout})
}

func listRemoteModelsWithClient(conn types.ModelConnection, client *http.Client) ([]types.RemoteModel, error) {
	req, baseURL, err := buildModelsRequest(conn)
	if err != nil {
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		if netErr, ok := err.(interface{ Timeout() bool }); ok && netErr.Timeout() {
			return nil, fmt.Errorf("hết thời gian chờ kết nối tới %s", baseURL)
		}
		return nil, fmt.Errorf("không kết nối được: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("server trả về lỗi %d", resp.StatusCode)
	}

	var parsed remoteModelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("không đọc được response /models (JSON không hợp lệ): %w", err)
	}

	models := make([]types.RemoteModel, 0, len(parsed.Data)+len(parsed.Models))
	for _, d := range parsed.Data {
		if d.ID == "" {
			continue
		}
		models = append(models, types.RemoteModel{ID: d.ID, DisplayName: d.ID})
	}
	if len(models) == 0 {
		for _, m := range parsed.Models {
			if m.Name == "" {
				continue
			}
			models = append(models, types.RemoteModel{ID: m.Name, DisplayName: m.Name})
		}
	}

	return models, nil
}

// SetDefault đặt kết nối id làm mặc định duy nhất, bỏ cờ mặc định của mọi kết nối khác.
// Trả về ErrNotFound nếu id không tồn tại.
func (r *Repository) SetDefault(id int64) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("mở transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`UPDATE model_connections SET is_default = 0 WHERE is_default = 1 AND id != ?`, id); err != nil {
		return fmt.Errorf("bỏ cờ mặc định cũ: %w", err)
	}

	res, err := tx.Exec(`UPDATE model_connections SET is_default = 1, updated_at = datetime('now') WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("đặt kết nối %d làm mặc định: %w", id, err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}

	return tx.Commit()
}
