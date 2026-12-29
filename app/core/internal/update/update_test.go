package update_test

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/updater"

	"sora-agent-studio/core/internal/update"
)

// noopHost implements updater.Host với các thao tác no-op — đủ để tạo
// updater.Updater trong test mà không cần ứng dụng Wails thật.
type noopHost struct{}

func (noopHost) Emit(string, ...any) bool                 { return false }
func (noopHost) OnEvent(string, func(any)) func()          { return func() {} }
func (noopHost) OpenWindow(updater.WindowOptions) updater.WindowHandle {
	return noopWindow{}
}
func (noopHost) Quit() {}

type noopWindow struct{}

func (noopWindow) EmitEvent(string, ...any) bool { return false }
func (noopWindow) Show()                         {}
func (noopWindow) Close()                        {}

// fakeProvider mô phỏng một provider updater, trả về kết quả/lỗi cố định
// thay vì gọi GitHub thật — dùng để test offline.
type fakeProvider struct {
	release *updater.Release
	err     error
}

func (fakeProvider) Name() string { return "fake" }

func (f fakeProvider) Check(context.Context, updater.CheckRequest) (*updater.Release, error) {
	return f.release, f.err
}

func (fakeProvider) Download(context.Context, *updater.Release, io.Writer, func(written, total int64)) error {
	return nil
}

func newUpdaterWith(t *testing.T, provider updater.Provider) *updater.Updater {
	t.Helper()
	u := updater.New(noopHost{})
	cfg := updater.Config{
		CurrentVersion: "1.0.0",
		Providers:      []updater.Provider{provider},
		Window:         updater.WindowNone,
	}
	if err := u.Init(cfg); err != nil {
		t.Fatalf("Init() lỗi: %v", err)
	}
	return u
}

func TestCheck_ReleaseMoiHon(t *testing.T) {
	want := &updater.Release{Version: "2.0.0"}
	u := newUpdaterWith(t, fakeProvider{release: want})

	rel, err := u.Check(context.Background())
	if err != nil {
		t.Fatalf("Check() lỗi không mong đợi: %v", err)
	}
	if rel == nil || rel.Version != "2.0.0" {
		t.Fatalf("Check() = %+v, muốn release version 2.0.0", rel)
	}
}

func TestCheck_CuHonHoacBang(t *testing.T) {
	// Theo hợp đồng updater.Provider, provider tự so sánh version và trả
	// (nil, nil) khi không có bản mới hơn — áp dụng cho cả hai trường hợp
	// "cũ hơn" và "bằng" version hiện tại.
	u := newUpdaterWith(t, fakeProvider{release: nil, err: nil})

	rel, err := u.Check(context.Background())
	if err != nil {
		t.Fatalf("Check() lỗi không mong đợi: %v", err)
	}
	if rel != nil {
		t.Fatalf("Check() = %+v, muốn nil (đã là bản mới nhất)", rel)
	}
}

func TestConfig_TraVeCauHinhHopLe(t *testing.T) {
	cfg, err := update.Config("duonghuan2122000/sora-agent-studio", "1.0.0", "")
	if err != nil {
		t.Fatalf("Config() lỗi không mong đợi: %v", err)
	}
	if cfg.CurrentVersion != "1.0.0" {
		t.Errorf("CurrentVersion = %q, muốn 1.0.0", cfg.CurrentVersion)
	}
	if len(cfg.Providers) != 1 {
		t.Errorf("Providers = %d phần tử, muốn 1", len(cfg.Providers))
	}
	if cfg.Window != updater.WindowNone {
		t.Error("Window muốn updater.WindowNone (headless)")
	}
}

func TestConfig_RepoSaiDinhDang(t *testing.T) {
	if _, err := update.Config("khong-co-dau-gach-cheo", "1.0.0", ""); err == nil {
		t.Fatal("Config() muốn lỗi khi repo không đúng định dạng owner/repo")
	}
}

func TestCheck_LoiMang_KhongCrash(t *testing.T) {
	u := newUpdaterWith(t, fakeProvider{err: errors.New("mô phỏng lỗi mạng")})

	rel, err := u.Check(context.Background())
	if err == nil {
		t.Fatal("Check() muốn trả lỗi khi provider lỗi mạng")
	}
	if rel != nil {
		t.Fatalf("Check() = %+v, muốn nil khi lỗi", rel)
	}
}
