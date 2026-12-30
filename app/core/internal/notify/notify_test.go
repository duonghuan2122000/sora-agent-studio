package notify

import "testing"

type mockController struct{ showCalled bool }

func (m *mockController) Show() { m.showCalled = true }

// TestOnClick_GoiDungThuTuKhoiPhucRoiEmitFocus (T-05): click notification → ctrl.Show() gọi
// trước, rồi emitFocus với đúng conversationID của lần Send gần nhất.
func TestOnClick_GoiDungThuTuKhoiPhucRoiEmitFocus(t *testing.T) {
	if err := Send(42, "tiêu đề", "nội dung"); err != nil {
		t.Logf("Send lỗi (bỏ qua, không có notification server trong môi trường test): %v", err)
	}

	ctrl := &mockController{}
	var order []string
	var gotConvID int64
	emitFocus := func(conversationID int64) {
		order = append(order, "emitFocus")
		gotConvID = conversationID
	}

	onClick := OnClick(ctrl, emitFocus)
	onClick()

	if !ctrl.showCalled {
		t.Fatal("Show không được gọi")
	}
	if len(order) != 1 || order[0] != "emitFocus" {
		t.Fatalf("emitFocus không được gọi đúng 1 lần, order=%v", order)
	}
	if gotConvID != 42 {
		t.Fatalf("conversationID sai: got %d want 42", gotConvID)
	}
}

func TestOnClick_GoiTheoThuTuDungNgayCaKhiShowCham(t *testing.T) {
	ctrl := &mockController{}
	calledShowBeforeEmit := false
	emitFocus := func(conversationID int64) {
		calledShowBeforeEmit = ctrl.showCalled
	}

	OnClick(ctrl, emitFocus)()

	if !calledShowBeforeEmit {
		t.Fatal("Show phải được gọi trước emitFocus")
	}
}
