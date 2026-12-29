# Đặc tả tính năng: Nhận diện URL trong câu hỏi

**Mã PBI**: K-01
**Hạng mục lộ trình**: K-01
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

Bước nền tảng cho làn `K` (Crawl URL trong Hỏi đáp): cần một hàm nhận diện đáng tin cậy để biết câu hỏi của người dùng có chứa một URL hợp lệ (`http://` hoặc `https://`) hay không, và trích ra đúng URL đó, trước khi các hạng mục sau (K-02..K-05) dùng để quyết định có crawl trang web hay không.

## Kịch bản & luồng người dùng

### Luồng chính
Hệ thống nhận một câu hỏi dạng text. Nếu câu hỏi chứa một URL `http://`/`https://` hợp lệ, hệ thống nhận diện đúng và trả về URL đó để dùng ở bước crawl sau này (K-02+).

### Kịch bản chấp nhận
1. Câu hỏi "Tóm tắt nội dung trang https://example.com/blog/post-1 giúp tôi" → nhận diện đúng URL `https://example.com/blog/post-1`.
2. Câu hỏi không chứa URL (ví dụ câu hỏi thường, hoặc chỉ có domain không có scheme như "example.com", hoặc một địa chỉ email) → không nhận diện ra URL nào.
3. Câu hỏi chứa nhiều URL → nhận diện URL đầu tiên (phạm vi `K-01` chỉ xử lý 1 URL; xử lý nhiều URL không thuộc phạm vi này).

### Trường hợp biên
- URL có dấu câu đi liền ngay sau (ví dụ dấu `.`, `,` ở cuối câu) → không được lẫn dấu câu đó vào URL nhận diện được.
- URL nằm trong dấu ngoặc đơn/kép → không lẫn ký tự ngoặc vào URL.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI nhận diện đúng URL khi câu hỏi chứa một chuỗi bắt đầu bằng `http://` hoặc `https://` theo đúng cú pháp URL.
- **FR-002**: Hệ thống PHẢI không nhận diện ra URL nào khi câu hỏi không chứa scheme `http`/`https` hợp lệ (domain trần, email, scheme khác như `ftp://`).
- **FR-003**: Khi câu hỏi chứa nhiều URL, hệ thống PHẢI trả về đúng URL đầu tiên xuất hiện.
- **FR-004**: Hệ thống PHẢI loại bỏ dấu câu/ký tự bao quanh (dấu chấm cuối câu, dấu phẩy, ngoặc đơn/kép) không thuộc về URL thật.

## Tiêu chí thành công

- **SC-001**: Với tập câu hỏi mẫu có URL hợp lệ ở nhiều vị trí trong câu, hàm nhận diện trả đúng URL mong đợi trong mọi trường hợp test.
- **SC-002**: Với tập câu hỏi mẫu không có URL hợp lệ (domain trần, email, scheme khác), hàm nhận diện không trả về URL nào.
- **SC-003**: `go test`/`go vet` qua, không phá test cũ.

## Giả định

- Chỉ xử lý 1 URL đầu tiên trong câu hỏi (đủ cho luồng K-05 sau này: 1 câu hỏi → crawl 1 trang); xử lý nhiều URL trong 1 câu hỏi để ngoài phạm vi.
- Đặt hàm trong package mới `internal/webcrawl` (BE thuần Go) — không cần thêm field/event mới trong `types.go`/`types.ts`/`events.go`/`events.ts` ở hạng mục này, vì FE chưa cần biết gì về việc nhận diện URL (chỉ BE dùng nội bộ khi ghép vào `SendMessage` ở K-05).

## Ngoài phạm vi

- Gọi HTTP thật tới URL đã nhận diện (là `K-02`).
- Xử lý nhiều URL trong cùng 1 câu hỏi.
- Validate URL có thể truy cập được hay không (chỉ validate cú pháp ở bước này).
