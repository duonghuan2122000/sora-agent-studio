package tray

import "testing"

type mockController struct {
	showCalled bool
	quitCalled bool
}

func (m *mockController) Show() { m.showCalled = true }
func (m *mockController) Quit() { m.quitCalled = true }

// mockMenuItem lưu lại callback được gán qua Click, để test gọi thủ công thay vì
// click chuột thật (không cần systray.Run/icon tray thật).
type mockMenuItem struct {
	fn func()
}

func (m *mockMenuItem) Click(fn func()) { m.fn = fn }

func TestWireMenu_HienUngDungGoiDungHamKhoiPhuc(t *testing.T) {
	show := &mockMenuItem{}
	quit := &mockMenuItem{}
	ctrl := &mockController{}
	WireMenu(show, quit, ctrl)

	show.fn()
	if !ctrl.showCalled {
		t.Fatal("Show không được gọi")
	}
	if ctrl.quitCalled {
		t.Fatal("Quit không được gọi nhầm khi bấm Hiện ứng dụng")
	}
}

func TestWireMenu_ThoatHanGoiDungHamThoat(t *testing.T) {
	show := &mockMenuItem{}
	quit := &mockMenuItem{}
	ctrl := &mockController{}
	WireMenu(show, quit, ctrl)

	quit.fn()
	if !ctrl.quitCalled {
		t.Fatal("Quit không được gọi")
	}
	if ctrl.showCalled {
		t.Fatal("Show không được gọi nhầm khi bấm Thoát hẳn")
	}
}

func TestWireDoubleClick_GoiDungHamKhoiPhuc(t *testing.T) {
	ctrl := &mockController{}
	onDClick := WireDoubleClick(ctrl)

	onDClick(nil)

	if !ctrl.showCalled {
		t.Fatal("Show không được gọi")
	}
	if ctrl.quitCalled {
		t.Fatal("Quit không được gọi nhầm khi double-click")
	}
}

type mockCloseCanceller struct {
	cancelled bool
}

func (m *mockCloseCanceller) Cancel() { m.cancelled = true }

func TestHandleClosing_ChanDongVaAnCuaSo(t *testing.T) {
	canceller := &mockCloseCanceller{}
	hidden := false

	HandleClosing(canceller, func() { hidden = true })

	if !canceller.cancelled {
		t.Fatal("đóng cửa sổ mặc định không bị chặn")
	}
	if !hidden {
		t.Fatal("hàm ẩn cửa sổ không được gọi")
	}
}
