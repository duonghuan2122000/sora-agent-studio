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

	"sora-agent-studio/core/internal/crypto"
	"sora-agent-studio/core/pkg/types"
)

// testHTTPTimeout là thời gian chờ tối đa khi gọi thử kết nối (TestConnection).
const testHTTPTimeout = 5 * time.Second

// ErrNotFound trả về khi thao tác trên một id không tồn tại.
var ErrNotFound = errors.New("không tìm thấy kết nối")

// ErrNoDefault trả về khi chưa có kết nối nào được đặt làm mặc định (dùng cho M-08).
var ErrNoDefault = errors.New("chưa có kết nối model mặc định")

// Repository bọc *sql.DB để thao tác CRUD bảng model_connections. api_key được
// mã hoá tại rest (AES-256-GCM) qua cipher trước khi ghi DB, giải mã khi đọc ra.
type Repository struct {
	db     *sql.DB
	cipher *crypto.Cipher
}

// New tạo Repository từ db đã mở và migrate, cipher dùng để mã hoá/giải mã api_key.
// Tự động mã hoá lại một lần các api_key còn ở dạng plaintext cũ (từ S-02) nếu có.
func New(db *sql.DB, cipher *crypto.Cipher) *Repository {
	r := &Repository{db: db, cipher: cipher}
	if err := r.encryptLegacyPlaintextKeys(); err != nil {
		println("Cảnh báo: migration mã hoá api_key thất bại:", err.Error())
	}
	return r
}

// encryptLegacyPlaintextKeys quét toàn bộ model_connections, mã hoá lại (một lần)
// mọi api_key còn ở dạng plaintext (chưa có prefix "v1:" do crypto.Encrypt tạo ra).
func (r *Repository) encryptLegacyPlaintextKeys() error {
	rows, err := r.db.Query(`SELECT id, api_key FROM model_connections WHERE api_key != ''`)
	if err != nil {
		return fmt.Errorf("quét api_key cũ: %w", err)
	}
	type pending struct {
		id  int64
		key string
	}
	var toEncrypt []pending
	for rows.Next() {
		var p pending
		if err := rows.Scan(&p.id, &p.key); err != nil {
			_ = rows.Close()
			return fmt.Errorf("scan api_key cũ: %w", err)
		}
		if !crypto.IsEncrypted(p.key) {
			toEncrypt = append(toEncrypt, p)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_ = rows.Close()

	for _, p := range toEncrypt {
		encrypted, err := r.cipher.Encrypt(p.key)
		if err != nil {
			return fmt.Errorf("mã hoá api_key id %d: %w", p.id, err)
		}
		if _, err := r.db.Exec(`UPDATE model_connections SET api_key = ? WHERE id = ?`, encrypted, p.id); err != nil {
			return fmt.Errorf("ghi api_key đã mã hoá id %d: %w", p.id, err)
		}
	}
	return nil
}

// List trả về toàn bộ kết nối, sắp xếp theo id tăng dần.
func (r *Repository) List() ([]types.ModelConnection, error) {
	rows, err := r.db.Query(`
		SELECT id, name, base_url, api_key, default_model_id, auth_header, is_default, available_models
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
		var availableModelsJSON string
		if err := rows.Scan(&c.ID, &c.Name, &c.BaseURL, &c.APIKey, &c.DefaultModelID, &c.AuthHeader, &isDefault, &availableModelsJSON); err != nil {
			return nil, fmt.Errorf("scan model_connections: %w", err)
		}
		c.IsDefault = isDefault != 0
		decrypted, err := r.cipher.Decrypt(c.APIKey)
		if err != nil {
			return nil, fmt.Errorf("giải mã api_key id %d: %w", c.ID, err)
		}
		c.APIKey = decrypted
		c.AvailableModels = make([]types.RemoteModel, 0)
		if availableModelsJSON != "" {
			if err := json.Unmarshal([]byte(availableModelsJSON), &c.AvailableModels); err != nil {
				return nil, fmt.Errorf("giải mã available_models id %d: %w", c.ID, err)
			}
		}
		result = append(result, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("đọc model_connections: %w", err)
	}
	return result, nil
}

// GetDefault trả về kết nối đang được đặt làm mặc định (dùng để gọi LLM ở M-08).
// Trả về ErrNoDefault nếu chưa có kết nối nào là mặc định.
func (r *Repository) GetDefault() (types.ModelConnection, error) {
	conns, err := r.List()
	if err != nil {
		return types.ModelConnection{}, err
	}
	for _, c := range conns {
		if c.IsDefault {
			return c, nil
		}
	}
	return types.ModelConnection{}, ErrNoDefault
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

	encryptedKey, err := r.cipher.Encrypt(conn.APIKey)
	if err != nil {
		return types.ModelConnection{}, fmt.Errorf("mã hoá api_key: %w", err)
	}

	if conn.AvailableModels == nil {
		conn.AvailableModels = []types.RemoteModel{}
	}
	availableModelsJSON, err := json.Marshal(conn.AvailableModels)
	if err != nil {
		return types.ModelConnection{}, fmt.Errorf("mã hoá available_models: %w", err)
	}

	if conn.ID == 0 {
		res, err := tx.Exec(`
			INSERT INTO model_connections (name, base_url, api_key, default_model_id, auth_header, is_default, available_models, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, datetime('now'))
		`, conn.Name, conn.BaseURL, encryptedKey, conn.DefaultModelID, conn.AuthHeader, isDefault, string(availableModelsJSON))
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
			SET name = ?, base_url = ?, api_key = ?, default_model_id = ?, auth_header = ?, is_default = ?, available_models = ?, updated_at = datetime('now')
			WHERE id = ?
		`, conn.Name, conn.BaseURL, encryptedKey, conn.DefaultModelID, conn.AuthHeader, isDefault, string(availableModelsJSON), conn.ID)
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
