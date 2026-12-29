# Kế hoạch triển khai: H-01 — Fix tiêu đề hội thoại vỡ UTF-8

**Chế độ**: gọn (BE, 1 làn, 1h)

## File thêm/sửa

- `app/core/app.go` (`SaveMessage`, dòng ~226-230): đổi
  ```go
  title := content
  if len(title) > 80 {
      title = title[:80]
  }
  ```
  thành trim trước (`strings.TrimSpace`) rồi cắt theo rune:
  ```go
  title := strings.TrimSpace(content)
  if runes := []rune(title); len(runes) > 80 {
      title = string(runes[:80])
  }
  ```
- `app/core/app_test.go`: thêm test `SaveMessage` với câu hỏi tiếng Việt có dấu dài hơn 80 ký tự → tiêu đề đúng 80 rune, không chứa byte lỗi; câu hỏi có khoảng trắng/xuống dòng đầu-cuối → tiêu đề đã trim.

## Quyết định kỹ thuật

- Dùng `[]rune(...)` (đã có sẵn pattern tương tự trong codebase cho xử lý UTF-8, vd `internal/history`) thay vì thư viện ngoài — chuẩn Go cho cắt chuỗi an toàn theo ký tự.
- `strings` đã là import chuẩn, không cần thêm dependency.

## Rủi ro

- Không ảnh hưởng hành vi với câu hỏi ≤ 80 ký tự không có khoảng trắng thừa (không đổi kết quả).
