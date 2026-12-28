package connections

import (
	"database/sql"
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
