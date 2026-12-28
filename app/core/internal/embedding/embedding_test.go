package embedding

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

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
	return New(db)
}

func insertTestFile(t *testing.T, db *sql.DB) int64 {
	t.Helper()
	res, err := db.Exec(`INSERT INTO files (path, name, file_type) VALUES (?, ?, ?)`, "/tmp/a.md", "a.md", "md")
	if err != nil {
		t.Fatalf("insert file test: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("lastInsertId: %v", err)
	}
	return id
}

func TestHasChunks(t *testing.T) {
	repo := newTestRepo(t)
	fileID := insertTestFile(t, repo.db)

	has, err := repo.HasChunks(fileID)
	if err != nil {
		t.Fatalf("HasChunks (chưa có chunk): %v", err)
	}
	if has {
		t.Fatalf("HasChunks = true, muốn false khi chưa có chunk nào")
	}

	if _, err := repo.SaveChunks(fileID, []string{"H1"}, []string{"nội dung 1"}); err != nil {
		t.Fatalf("SaveChunks: %v", err)
	}

	has, err = repo.HasChunks(fileID)
	if err != nil {
		t.Fatalf("HasChunks (đã có chunk): %v", err)
	}
	if !has {
		t.Fatalf("HasChunks = false, muốn true sau khi đã SaveChunks")
	}
}

func TestSaveChunksLinksToFile(t *testing.T) {
	repo := newTestRepo(t)
	fileID := insertTestFile(t, repo.db)

	ids, err := repo.SaveChunks(fileID, []string{"H1", "H2"}, []string{"nội dung 1", "nội dung 2"})
	if err != nil {
		t.Fatalf("SaveChunks lỗi: %v", err)
	}
	if len(ids) != 2 {
		t.Fatalf("muốn 2 id, được %d", len(ids))
	}

	var gotFileID int64
	var heading, content string
	if err := repo.db.QueryRow(`SELECT file_id, heading, content FROM chunks WHERE id = ?`, ids[0]).
		Scan(&gotFileID, &heading, &content); err != nil {
		t.Fatalf("query chunk vừa lưu: %v", err)
	}
	if gotFileID != fileID || heading != "H1" || content != "nội dung 1" {
		t.Fatalf("chunk lưu sai: fileID=%d heading=%q content=%q", gotFileID, heading, content)
	}
}

func TestGenerateAndSaveSuccess(t *testing.T) {
	repo := newTestRepo(t)
	fileID := insertTestFile(t, repo.db)
	ids, err := repo.SaveChunks(fileID, []string{"H1", "H2"}, []string{"đoạn 1", "đoạn 2"})
	if err != nil {
		t.Fatalf("SaveChunks lỗi: %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/embeddings" {
			t.Fatalf("path không đúng: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Fatalf("header auth không đúng: %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"index":1,"embedding":[0.3,0.4]},{"index":0,"embedding":[0.1,0.2]}]}`))
	}))
	defer server.Close()

	conn := types.ModelConnection{BaseURL: server.URL, APIKey: "secret", AuthHeader: "Authorization"}
	if err := repo.GenerateAndSave(conn, "text-embed-1", ids, []string{"đoạn 1", "đoạn 2"}); err != nil {
		t.Fatalf("GenerateAndSave lỗi: %v", err)
	}

	var vectorRaw string
	if err := repo.db.QueryRow(`SELECT vector FROM embeddings WHERE chunk_id = ?`, ids[0]).Scan(&vectorRaw); err != nil {
		t.Fatalf("query embedding chunk 0: %v", err)
	}
	var vector []float64
	if err := json.Unmarshal([]byte(vectorRaw), &vector); err != nil {
		t.Fatalf("decode vector: %v", err)
	}
	if len(vector) != 2 || vector[0] != 0.1 || vector[1] != 0.2 {
		t.Fatalf("embedding map sai theo index: %v", vector)
	}
}

func TestGenerateAndSaveHTTPError(t *testing.T) {
	repo := newTestRepo(t)
	fileID := insertTestFile(t, repo.db)
	ids, err := repo.SaveChunks(fileID, []string{"H1"}, []string{"đoạn 1"})
	if err != nil {
		t.Fatalf("SaveChunks lỗi: %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	conn := types.ModelConnection{BaseURL: server.URL}
	if err := repo.GenerateAndSave(conn, "text-embed-1", ids, []string{"đoạn 1"}); err == nil {
		t.Fatal("muốn lỗi khi server trả 500, nhưng không có lỗi")
	}
}
