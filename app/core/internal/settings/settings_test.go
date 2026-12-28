package settings

import (
	"database/sql"
	"testing"

	"sora-agent-studio/core/internal/database"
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

func TestDefaultSystemPromptSeedKhiDBRong(t *testing.T) {
	repo := newTestRepo(t)

	value, err := repo.Get("system_prompt")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if value == "" {
		t.Fatalf("expected giá trị mặc định cho system_prompt, got rỗng")
	}
}

func TestGetKeyChuaTonTaiTraVeRong(t *testing.T) {
	repo := newTestRepo(t)

	value, err := repo.Get("khong_ton_tai")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if value != "" {
		t.Fatalf("expected rỗng, got %q", value)
	}
}

func TestSaveVaGetLai(t *testing.T) {
	repo := newTestRepo(t)

	if err := repo.Save("user_prompt_default", "Tóm tắt nội dung file này."); err != nil {
		t.Fatalf("save: %v", err)
	}

	value, err := repo.Get("user_prompt_default")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if value != "Tóm tắt nội dung file này." {
		t.Fatalf("unexpected value: %q", value)
	}
}

func TestSaveGhiDeGiaTriCu(t *testing.T) {
	repo := newTestRepo(t)

	if err := repo.Save("system_prompt", "prompt cũ"); err != nil {
		t.Fatalf("save 1: %v", err)
	}
	if err := repo.Save("system_prompt", "prompt mới"); err != nil {
		t.Fatalf("save 2: %v", err)
	}

	value, err := repo.Get("system_prompt")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if value != "prompt mới" {
		t.Fatalf("expected ghi đè thành 'prompt mới', got %q", value)
	}
}
