package parser

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xuri/excelize/v2"
)

func writeTestXLSX(t *testing.T, dir string) string {
	t.Helper()
	f := excelize.NewFile()
	defer f.Close()

	// Sheet1 (mặc định) có sẵn tên "Sheet1", đổi lại cho rõ và thêm dữ liệu.
	f.SetSheetName("Sheet1", "Nhan vien")
	f.SetCellValue("Nhan vien", "A1", "Ten")
	f.SetCellValue("Nhan vien", "B1", "Tuoi")
	f.SetCellValue("Nhan vien", "A2", "An")
	f.SetCellValue("Nhan vien", "B2", 30)
	f.SetCellValue("Nhan vien", "A3", "Binh")
	// B3 để trống có chủ ý để test ô trống xen giữa.
	f.SetCellValue("Nhan vien", "A4", "Chi")
	f.SetCellValue("Nhan vien", "B4", "2024-01-15")

	idx, err := f.NewSheet("Don hang")
	if err != nil {
		t.Fatalf("tạo sheet thất bại: %v", err)
	}
	f.SetCellValue("Don hang", "A1", "Ma")
	f.SetCellValue("Don hang", "A2", "DH001")
	f.SetActiveSheet(idx)

	path := filepath.Join(dir, "sample.xlsx")
	if err := f.SaveAs(path); err != nil {
		t.Fatalf("lưu file xlsx thất bại: %v", err)
	}
	return path
}

func TestParseExcel_XLSXNhieuSheet(t *testing.T) {
	dir := t.TempDir()
	path := writeTestXLSX(t, dir)

	sheets, err := ParseExcel(path)
	if err != nil {
		t.Fatalf("ParseExcel lỗi: %v", err)
	}
	if len(sheets) != 2 {
		t.Fatalf("muốn 2 sheet, nhận %d", len(sheets))
	}
	if sheets[0].Name != "Nhan vien" || sheets[1].Name != "Don hang" {
		t.Fatalf("thứ tự/tên sheet sai: %+v", sheets)
	}
}

func TestParseExcel_OTrongVaSoNgay(t *testing.T) {
	dir := t.TempDir()
	path := writeTestXLSX(t, dir)

	sheets, err := ParseExcel(path)
	if err != nil {
		t.Fatalf("ParseExcel lỗi: %v", err)
	}
	rows := sheets[0].Rows
	if len(rows) != 4 {
		t.Fatalf("muốn 4 hàng, nhận %d: %+v", len(rows), rows)
	}

	// Hàng 3 (Binh, ""): cột B phải là chuỗi rỗng, không bị lệch/mất cột.
	row3 := rows[2]
	if len(row3) < 2 || row3[0] != "Binh" || row3[1] != "" {
		t.Fatalf("hàng ô trống không đúng: %+v", row3)
	}

	// Hàng 2 (An, 30): giá trị số giữ nguyên dạng chuỗi hiển thị "30".
	row2 := rows[1]
	if row2[0] != "An" || row2[1] != "30" {
		t.Fatalf("hàng số không đúng: %+v", row2)
	}

	// Hàng 4 (Chi, ngày): giá trị ngày giữ nguyên chuỗi đã nhập.
	row4 := rows[3]
	if row4[0] != "Chi" || row4[1] != "2024-01-15" {
		t.Fatalf("hàng ngày tháng không đúng: %+v", row4)
	}
}

func TestParseExcel_CSV(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "don-hang.csv")
	content := "Ma,So luong\nDH001,5\nDH002,\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("ghi file csv thất bại: %v", err)
	}

	sheets, err := ParseExcel(path)
	if err != nil {
		t.Fatalf("ParseExcel lỗi: %v", err)
	}
	if len(sheets) != 1 {
		t.Fatalf("csv phải trả về đúng 1 sheet, nhận %d", len(sheets))
	}
	if sheets[0].Name != "don-hang" {
		t.Fatalf("tên sheet csv sai: %q", sheets[0].Name)
	}
	if len(sheets[0].Rows) != 3 {
		t.Fatalf("muốn 3 hàng, nhận %d: %+v", len(sheets[0].Rows), sheets[0].Rows)
	}
	if sheets[0].Rows[2][1] != "" {
		t.Fatalf("ô trống cuối dòng csv không đúng: %+v", sheets[0].Rows[2])
	}
}

func TestParseExcel_FileHongHoacKhongTonTai(t *testing.T) {
	if _, err := ParseExcel("/khong-ton-tai/abc.xlsx"); err == nil {
		t.Fatal("muốn lỗi khi file không tồn tại, nhưng không có lỗi")
	}

	dir := t.TempDir()
	badPath := filepath.Join(dir, "hong.xlsx")
	if err := os.WriteFile(badPath, []byte("khong-phai-xlsx"), 0o644); err != nil {
		t.Fatalf("ghi file hỏng thất bại: %v", err)
	}
	if _, err := ParseExcel(badPath); err == nil {
		t.Fatal("muốn lỗi khi file xlsx hỏng, nhưng không có lỗi")
	}

	if _, err := ParseExcel(filepath.Join(dir, "abc.txt")); err == nil {
		t.Fatal("muốn lỗi khi định dạng không hỗ trợ, nhưng không có lỗi")
	}
}
