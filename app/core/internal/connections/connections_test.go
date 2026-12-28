package connections

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"sora-agent-studio/core/internal/crypto"
	"sora-agent-studio/core/internal/database"
	"sora-agent-studio/core/pkg/types"
)

func newTestRepo(t *testing.T) *Repository {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("mở db test: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate db test: %v", err)
	}
	key, err := crypto.LoadOrCreateMasterKey(filepath.Join(t.TempDir(), "master.key"))
	if err != nil {
		t.Fatalf("tạo master key test: %v", err)
	}
	c, err := crypto.NewCipher(key)
	if err != nil {
		t.Fatalf("tạo cipher test: %v", err)
	}
	return New(db, c)
}

func TestSaveCreateAndList(t *testing.T) {
	repo := newTestRepo(t)

	saved, err := repo.Save(types.ModelConnection{
		Name:           "OpenAI",
		BaseURL:        "https://api.openai.com/v1",
		APIKey:         "sk-xxx",
		DefaultModelID: "gpt-4o",
		AuthHeader:     "Authorization",
		IsDefault:      true,
	})
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if saved.ID == 0 {
		t.Fatalf("expected ID được gán, got 0")
	}

	list, err := repo.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 || list[0].Name != "OpenAI" || !list[0].IsDefault {
		t.Fatalf("unexpected list: %+v", list)
	}
}

func TestSaveUpdate(t *testing.T) {
	repo := newTestRepo(t)

	saved, err := repo.Save(types.ModelConnection{Name: "A", BaseURL: "https://a", AuthHeader: "Authorization"})
	if err != nil {
		t.Fatalf("save: %v", err)
	}

	saved.Name = "A2"
	updated, err := repo.Save(saved)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.ID != saved.ID || updated.Name != "A2" {
		t.Fatalf("unexpected updated: %+v", updated)
	}

	list, _ := repo.List()
	if len(list) != 1 {
		t.Fatalf("expected vẫn 1 bản ghi sau update, got %d", len(list))
	}
}

func TestSaveUpdateNotFound(t *testing.T) {
	repo := newTestRepo(t)

	_, err := repo.Save(types.ModelConnection{ID: 999, Name: "X"})
	if err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestOnlyOneDefaultAtATime(t *testing.T) {
	repo := newTestRepo(t)

	first, err := repo.Save(types.ModelConnection{Name: "A", BaseURL: "https://a", IsDefault: true})
	if err != nil {
		t.Fatalf("save first: %v", err)
	}

	second, err := repo.Save(types.ModelConnection{Name: "B", BaseURL: "https://b", IsDefault: true})
	if err != nil {
		t.Fatalf("save second: %v", err)
	}

	list, err := repo.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	defaultCount := 0
	for _, c := range list {
		if c.IsDefault {
			defaultCount++
			if c.ID != second.ID {
				t.Fatalf("expected kết nối mặc định là second (%d), got %d", second.ID, c.ID)
			}
		}
	}
	if defaultCount != 1 {
		t.Fatalf("expected đúng 1 kết nối mặc định, got %d", defaultCount)
	}

	// Chuyển mặc định về first bằng SetDefault, kiểm tra second không còn mặc định.
	if err := repo.SetDefault(first.ID); err != nil {
		t.Fatalf("set default: %v", err)
	}
	list, _ = repo.List()
	defaultCount = 0
	for _, c := range list {
		if c.IsDefault {
			defaultCount++
			if c.ID != first.ID {
				t.Fatalf("expected mặc định là first sau SetDefault, got %d", c.ID)
			}
		}
	}
	if defaultCount != 1 {
		t.Fatalf("expected đúng 1 kết nối mặc định sau SetDefault, got %d", defaultCount)
	}
}

func TestDelete(t *testing.T) {
	repo := newTestRepo(t)

	saved, err := repo.Save(types.ModelConnection{Name: "A", BaseURL: "https://a"})
	if err != nil {
		t.Fatalf("save: %v", err)
	}

	if err := repo.Delete(saved.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}

	list, _ := repo.List()
	if len(list) != 0 {
		t.Fatalf("expected list rỗng sau delete, got %d", len(list))
	}

	if err := repo.Delete(saved.ID); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound khi xoá lại, got %v", err)
	}
}

func TestAPIKeyEncryptedAtRest(t *testing.T) {
	repo := newTestRepo(t)

	saved, err := repo.Save(types.ModelConnection{Name: "A", BaseURL: "https://a", APIKey: "sk-plaintext-secret"})
	if err != nil {
		t.Fatalf("save: %v", err)
	}

	var raw string
	if err := repo.db.QueryRow(`SELECT api_key FROM model_connections WHERE id = ?`, saved.ID).Scan(&raw); err != nil {
		t.Fatalf("đọc cột api_key trực tiếp: %v", err)
	}
	if raw == "sk-plaintext-secret" {
		t.Fatalf("api_key vẫn lưu plaintext trong DB")
	}
	if !crypto.IsEncrypted(raw) {
		t.Fatalf("expected api_key trong DB ở dạng đã mã hoá, got %q", raw)
	}

	list, err := repo.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 || list[0].APIKey != "sk-plaintext-secret" {
		t.Fatalf("expected List() trả về api_key đã giải mã, got %+v", list)
	}
}

func TestEncryptLegacyPlaintextKeysOnStartup(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("mở db test: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate db test: %v", err)
	}
	// Chèn thẳng một api_key plaintext như dữ liệu cũ từ S-02 (trước khi có S-08).
	if _, err := db.Exec(`INSERT INTO model_connections (name, base_url, api_key) VALUES ('Legacy', 'https://x', 'sk-legacy-plaintext')`); err != nil {
		t.Fatalf("seed legacy row: %v", err)
	}

	key, err := crypto.LoadOrCreateMasterKey(filepath.Join(t.TempDir(), "master.key"))
	if err != nil {
		t.Fatalf("tạo master key: %v", err)
	}
	c, err := crypto.NewCipher(key)
	if err != nil {
		t.Fatalf("tạo cipher: %v", err)
	}

	repo := New(db, c) // New() phải tự mã hoá lại api_key plaintext đang có.

	var raw string
	if err := db.QueryRow(`SELECT api_key FROM model_connections WHERE name = 'Legacy'`).Scan(&raw); err != nil {
		t.Fatalf("đọc lại api_key: %v", err)
	}
	if raw == "sk-legacy-plaintext" {
		t.Fatalf("api_key cũ chưa được mã hoá lại sau migration")
	}
	if !crypto.IsEncrypted(raw) {
		t.Fatalf("expected api_key đã migration sang dạng mã hoá, got %q", raw)
	}

	list, err := repo.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 || list[0].APIKey != "sk-legacy-plaintext" {
		t.Fatalf("expected List() giải mã đúng giá trị gốc sau migration, got %+v", list)
	}
}

func TestTestConnectionSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/models" {
			t.Fatalf("expected path /models, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	result := testConnectionWithClient(types.ModelConnection{BaseURL: srv.URL}, srv.Client())
	if !result.OK {
		t.Fatalf("expected OK=true, got %+v", result)
	}
}

func TestTestConnectionHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	result := testConnectionWithClient(types.ModelConnection{BaseURL: srv.URL}, srv.Client())
	if result.OK {
		t.Fatalf("expected OK=false cho status 401, got %+v", result)
	}
	if result.Message == "" {
		t.Fatalf("expected message mô tả lỗi")
	}
}

func TestTestConnectionTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := &http.Client{Timeout: 5 * time.Millisecond}
	result := testConnectionWithClient(types.ModelConnection{BaseURL: srv.URL}, client)
	if result.OK {
		t.Fatalf("expected OK=false khi timeout, got %+v", result)
	}
	if result.Message == "" {
		t.Fatalf("expected message mô tả timeout")
	}
}

func TestListRemoteModelsOpenAIFormat(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"id":"gpt-4o"},{"id":"gpt-4o-mini"}]}`))
	}))
	defer srv.Close()

	models, err := listRemoteModelsWithClient(types.ModelConnection{BaseURL: srv.URL}, srv.Client())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(models) != 2 || models[0].ID != "gpt-4o" || models[0].DisplayName != "gpt-4o" {
		t.Fatalf("unexpected models: %+v", models)
	}
}

func TestListRemoteModelsOllamaFormat(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"models":[{"name":"llama3"}]}`))
	}))
	defer srv.Close()

	models, err := listRemoteModelsWithClient(types.ModelConnection{BaseURL: srv.URL}, srv.Client())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(models) != 1 || models[0].ID != "llama3" {
		t.Fatalf("unexpected models: %+v", models)
	}
}

func TestListRemoteModelsHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	_, err := listRemoteModelsWithClient(types.ModelConnection{BaseURL: srv.URL}, srv.Client())
	if err == nil {
		t.Fatalf("expected error cho status 401")
	}
}

func TestListRemoteModelsInvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`not json`))
	}))
	defer srv.Close()

	_, err := listRemoteModelsWithClient(types.ModelConnection{BaseURL: srv.URL}, srv.Client())
	if err == nil {
		t.Fatalf("expected error cho JSON không hợp lệ")
	}
}

func TestTestConnectionEmptyBaseURL(t *testing.T) {
	result := testConnectionWithClient(types.ModelConnection{}, http.DefaultClient)
	if result.OK {
		t.Fatalf("expected OK=false khi base URL rỗng")
	}
}

func TestGetDefaultNoDefault(t *testing.T) {
	repo := newTestRepo(t)

	_, err := repo.Save(types.ModelConnection{Name: "A", BaseURL: "https://a", APIKey: "k"})
	if err != nil {
		t.Fatalf("save: %v", err)
	}

	_, err = repo.GetDefault()
	if err != ErrNoDefault {
		t.Fatalf("expected ErrNoDefault, got %v", err)
	}
}

func TestGetDefaultReturnsDefault(t *testing.T) {
	repo := newTestRepo(t)

	_, err := repo.Save(types.ModelConnection{Name: "A", BaseURL: "https://a", APIKey: "k"})
	if err != nil {
		t.Fatalf("save a: %v", err)
	}
	saved, err := repo.Save(types.ModelConnection{Name: "B", BaseURL: "https://b", APIKey: "k2", IsDefault: true})
	if err != nil {
		t.Fatalf("save b: %v", err)
	}

	def, err := repo.GetDefault()
	if err != nil {
		t.Fatalf("get default: %v", err)
	}
	if def.ID != saved.ID || def.Name != "B" {
		t.Fatalf("unexpected default: %+v", def)
	}
}
