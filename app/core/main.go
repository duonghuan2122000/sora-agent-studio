package main

import (
	"embed"
	"fmt"
	"log"
	"os"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"sora-agent-studio/core/internal/tray"
	"sora-agent-studio/core/internal/update"
)

// appWindowController nối hành động menu tray tới API cửa sổ/app Wails thật (T-01).
type appWindowController struct {
	win *application.WebviewWindow
	app *application.App
}

func (c *appWindowController) Show() {
	c.win.Restore()
	c.win.Show()
	c.win.Focus()
}

func (c *appWindowController) Quit() {
	c.app.Quit()
}

// updaterRepo là repo GitHub chứa release (xem docs/release.md, U-02/U-03).
const updaterRepo = "duonghuan2122000/sora-agent-studio"

//go:embed all:frontend/dist
var assets embed.FS

// version lấy từ file VERSION ở root repo, ghi đè qua
// `-ldflags "-X main.version=..."` khi build (xem scripts/version.sh).
// Mặc định "dev" khi build không truyền ldflags (vd `go run`, test).
var version = "dev"

// updaterPublicKeyHex là khoá công khai Ed25519 (hex) để xác thực chữ ký
// release, ghi đè qua `-ldflags "-X main.updaterPublicKeyHex=..."` khi build
// (xem cmd/sign-release, U-05). Rỗng khi build dev — updater vẫn chạy được,
// chỉ không bắt buộc chữ ký.
var updaterPublicKeyHex = ""

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-version") {
		fmt.Println(version)
		return
	}

	log.Printf("sora-agent-studio version %s", version)

	app := application.New(application.Options{
		Name: "sora-agent-studio",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	app.RegisterService(application.NewService(NewApp(app)))

	if cfg, err := update.Config(updaterRepo, version, updaterPublicKeyHex); err != nil {
		log.Printf("updater: không cấu hình được (%v), bỏ qua kiểm tra cập nhật", err)
	} else if err := app.Updater.Init(cfg); err != nil {
		log.Printf("updater: Init lỗi (%v), bỏ qua kiểm tra cập nhật", err)
	}

	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "sora-agent-studio",
		Width:            1024,
		Height:           768,
		BackgroundColour: application.NewRGBA(27, 38, 54, 255),
	})

	// Khoá goroutine này vào 1 OS thread riêng trước khi chạy vòng lặp message của tray:
	// trên Windows, vòng lặp đó cần 1 thread cố định để nhận đúng message — energye/systray
	// tự LockOSThread() trong init(), nhưng đó là khoá goroutine main (chạy app.Run(), không
	// phải goroutine này), nên không đủ nếu thiếu dòng này (sửa sự cố crash khi chạy wails3 dev
	// trên Windows thật, không lộ ra khi build/test trên Linux vì GTK3 không có ràng buộc này).
	go func() {
		runtime.LockOSThread()
		tray.Run(&appWindowController{win: win, app: app})
	}()

	// T-02: bấm nút X chỉ ẩn cửa sổ xuống khay, không thoát app — chỉ "Thoát hẳn" ở tray mới
	// gọi app.Quit() thật (nhánh đó độc lập, không đi qua WindowClosing).
	win.OnWindowEvent(events.Common.WindowClosing, func(e *application.WindowEvent) {
		tray.HandleClosing(e, func() { win.Hide() })
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
