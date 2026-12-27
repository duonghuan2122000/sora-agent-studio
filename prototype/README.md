# Prototype UI

Prototype giao diện Sora Agent Studio, thiết kế bằng Claude Artifacts (Design canvas).

- Xem/chỉnh trực tiếp: https://claude.ai/artifact/PG89A5EsTbRb3mcDKjLdyK
- Các file `.dc.html` trong thư mục này là bản xuất tĩnh từ artifact trên, dùng để lưu lại lịch sử thiết kế trong repo. Để xem có tương tác (chuyển trạng thái, demo state...), mở trực tiếp bằng link artifact ở trên.

## Các màn hình

- `Components.dc.html` — Component Library (các UI control `sora-*`: button, input, tag, file-chip, tabs, chat-bubble, progress/spinner/avatar, modal)
- `Main.dc.html` — Hỏi đáp (màn hình chính): chat hợp nhất hỏi đáp + đọc/chuyển đổi file + phân tích tài liệu, có demo các state (đang xử lý, lỗi mạng, lỗi không xác định, kéo-thả file, chỉ số nổi bật ẩn/hiện)
- `Settings.dc.html` — Cài đặt: Kết nối Model & Provider (chuẩn OpenAI-compatible) và Prompt & Instruction (system prompt / user prompt mặc định)
- `canvas.json` — vị trí/kích thước các artboard trên canvas
