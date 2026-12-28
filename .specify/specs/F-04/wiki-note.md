# F-04 — Spike OCR cho PDF scan

**Loại hạng mục:** spike (đánh giá/thử nghiệm, giới hạn 3 giờ) — không phải thi công tính năng hoàn chỉnh.

## Việc đã làm

1. Cài thử engine OCR trong môi trường Linux cloud: `tesseract-ocr` (CLI) + data ngôn ngữ `tesseract-ocr-vie` qua `apt-get` — cài thành công, không cần mạng ngoài để tải model (nằm trong kho apt sẵn có), không cần CGO build riêng cho spike này (dùng qua CLI).
2. Tạo 1 PDF mẫu dạng ảnh scan (render text → PNG → PDF, có dấu tiếng Việt) bằng `convert` (ImageMagick) để giả lập PDF scan không có text layer.
3. Convert PDF → ảnh bằng `pdftoppm` (poppler-utils, 300 DPI), rồi chạy `tesseract <ảnh> - -l vie+eng` để trích text.
4. Kết quả: nhận dạng đúng 100% nội dung mẫu (bao gồm dấu thanh/dấu mũ tiếng Việt), thời gian OCR 1 trang < 1 giây.

## Kết luận

**Khả thi** trong môi trường cloud hiện tại với `tesseract-ocr` qua CLI (gọi từ Go bằng `os/exec`, tránh binding CGO phức tạp khi build đa nền tảng Wails).

- Chi phí cài đặt: nhẹ (~9MB), license mở (Apache 2.0).
- Độ chính xác: tốt trên ảnh text sạch có dấu tiếng Việt — nhưng mẫu thử là ảnh dựng sẵn (không nhiễu/nghiêng/mờ), **chưa phải ảnh scan thật**. Cần thử thêm với file scan thật (máy scan/điện thoại chụp, có nhiễu/nghiêng/độ phân giải thấp) ở hạng mục thi công thật sau này để xác nhận lại độ chính xác.
- Rủi ro triển khai đa nền tảng: Windows/macOS không có `tesseract` cài sẵn như Linux apt — cần đóng gói/cài kèm binary + traineddata theo từng OS khi thi công thật (không đánh giá được trong môi trường cloud hiện tại, cần máy thật — xem `X-03`).

Kết luận đầy đủ đã ghi vào `docs/nghiep-vu.md` mục 3.2 "Rủi ro cần lưu ý" (ngoại lệ được phép sửa docs/nghiep-vu.md trực tiếp trong PR hạng mục này, theo đúng mô tả trong `docs/lo-trinh.md`).

**Lưu ý chế độ `--batch`:** không sửa `docs/lo-trinh.md` và `wiki/` trong hạng mục này; việc đồng bộ `docs/lo-trinh.md` (đánh dấu ✅) và wiki để agent điều phối/`sora-wiki` xử lý sau khi gộp các PR song song.
