// Package tray khởi tạo icon khay hệ thống (system tray) với menu "Hiện ứng dụng"/"Thoát hẳn" (T-01).
package tray

import "github.com/energye/systray"

// WindowController là hành động menu tray gọi tới — tách khỏi *application.App/
// *application.WebviewWindow thật để test không cần app Wails/display thật.
type WindowController interface {
	Show()
	Quit()
}

// menuClicker là phần tối thiểu của *systray.MenuItem mà WireMenu cần — tách thành
// interface để test bằng mock, không cần systray.Run thật.
type menuClicker interface {
	Click(fn func())
}

// WireMenu gán đúng hành động cho 2 mục menu tray. Tách khỏi systray.Run thật để
// test được bằng mock menuClicker (T-01).
func WireMenu(show, quit menuClicker, ctrl WindowController) {
	show.Click(ctrl.Show)
	quit.Click(ctrl.Quit)
}

// WireDoubleClick trả về callback cho double-click icon tray, gọi đúng hành động khôi
// phục cửa sổ (ctrl.Show()) — cùng hành vi với menu "Hiện ứng dụng" (T-01). Tách thành
// hàm thuần để test bằng mock WindowController, không cần icon tray thật (T-03).
func WireDoubleClick(ctrl WindowController) func(systray.IMenu) {
	return func(systray.IMenu) {
		ctrl.Show()
	}
}

// Run khởi động systray thật (blocking) — gọi trong goroutine riêng từ main.go.
func Run(ctrl WindowController) {
	systray.Run(func() {
		show := systray.AddMenuItem("Hiện ứng dụng", "")
		quit := systray.AddMenuItem("Thoát hẳn", "")
		WireMenu(show, quit, ctrl)
		systray.SetOnDClick(WireDoubleClick(ctrl))
	}, func() {})
}

// closeCanceller là phần tối thiểu của *application.WindowEvent mà HandleClosing cần —
// tách thành interface để test bằng mock, không cần window Wails thật.
type closeCanceller interface {
	Cancel()
}

// HandleClosing hủy việc đóng cửa sổ mặc định và ẩn cửa sổ xuống khay thay vào đó (T-02).
// Gọi từ callback WindowClosing thật trong main.go.
func HandleClosing(e closeCanceller, hide func()) {
	e.Cancel()
	hide()
}
