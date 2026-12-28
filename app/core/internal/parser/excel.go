// Package parser đọc file tài liệu văn phòng và trả về struct trung gian
// dùng chung cho các bước xử lý sau (chuyển đổi .md, phân tích).
package parser

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/xuri/excelize/v2"
)

// Sheet là dữ liệu trung gian của một sheet Excel (hoặc một file CSV).
type Sheet struct {
	Name string
	Rows [][]string
}

// ParseExcel đọc file .xlsx hoặc .csv và trả về danh sách sheet, giữ nguyên
// thứ tự sheet/hàng/cột như trong file gốc. Ô trống được giữ nguyên vị trí
// (chuỗi rỗng), không làm lệch cột.
func ParseExcel(path string) ([]Sheet, error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".csv":
		return parseCSV(path)
	case ".xlsx":
		return parseXLSX(path)
	default:
		return nil, fmt.Errorf("parser excel: định dạng không hỗ trợ %q", ext)
	}
}

func parseXLSX(path string) ([]Sheet, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return nil, fmt.Errorf("parser excel: không mở được file %q: %w", path, err)
	}
	defer f.Close()

	names := f.GetSheetList()
	sheets := make([]Sheet, 0, len(names))
	for _, name := range names {
		rows, err := f.GetRows(name)
		if err != nil {
			return nil, fmt.Errorf("parser excel: không đọc được sheet %q: %w", name, err)
		}
		sheets = append(sheets, Sheet{Name: name, Rows: padRows(rows)})
	}
	return sheets, nil
}

func parseCSV(path string) ([]Sheet, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("parser excel: không mở được file %q: %w", path, err)
	}
	defer file.Close()

	r := csv.NewReader(file)
	r.FieldsPerRecord = -1 // cho phép số cột không đều giữa các hàng
	rows, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("parser excel: không đọc được csv %q: %w", path, err)
	}

	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	return []Sheet{{Name: name, Rows: rows}}, nil
}

// padRows đưa mọi hàng về đúng độ dài của hàng dài nhất trong sheet, vì
// excelize.GetRows cắt bớt các ô trống ở cuối hàng — nếu không pad, ô trống
// cuối hàng sẽ bị mất và các hàng ngắn hơn trông như lệch cột.
func padRows(rows [][]string) [][]string {
	maxLen := 0
	for _, row := range rows {
		if len(row) > maxLen {
			maxLen = len(row)
		}
	}
	for i, row := range rows {
		if len(row) < maxLen {
			padded := make([]string, maxLen)
			copy(padded, row)
			rows[i] = padded
		}
	}
	return rows
}
