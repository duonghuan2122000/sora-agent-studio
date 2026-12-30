// Package notify gửi OS notification khi câu trả lời hoàn tất lúc cửa sổ ẩn (T-05, nối từ
// tín hiệu nội bộ T-04).
package notify

import (
	"sync/atomic"

	"github.com/gen2brain/beeep"
)

var lastConversationID atomic.Int64

// Send gửi 1 notification hệ điều hành (best-effort — lỗi do nơi gọi tự bỏ qua, FR-002).
//
// shortcut: chỉ nhớ conversationID của lần gửi GẦN NHẤT để OnClick dùng khi người dùng click;
// nhiều notification chồng nhau sẽ lấy nhầm ID của cái mới nhất. Nâng cấp khi cần correlate
// đúng theo ID notification thật (D-Bus trả về uint32 riêng từng cái).
func Send(conversationID int64, title, message string) error {
	lastConversationID.Store(conversationID)
	return beeep.Notify(title, message, "")
}

// WindowController là phần tối thiểu để khôi phục cửa sổ khi click notification — khớp
// appWindowController thật (main.go) mà không cần import internal/tray.
type WindowController interface {
	Show()
}

// OnClick trả về hàm xử lý khi người dùng click notification: khôi phục cửa sổ rồi gọi
// emitFocus với conversationID của lần gửi gần nhất — tách thuần để test bằng mock, không
// cần notification server thật (cùng pattern tray.WireMenu/WireDoubleClick).
func OnClick(ctrl WindowController, emitFocus func(conversationID int64)) func() {
	return func() {
		ctrl.Show()
		emitFocus(lastConversationID.Load())
	}
}
