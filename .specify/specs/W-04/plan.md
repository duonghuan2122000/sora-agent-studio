# Kế hoạch triển khai: W-04 — Cập nhật tài liệu sau migrate Wails v3

## File sẽ sửa

- `CLAUDE.md` — mục "Build/lint/test (một khi có code)": `wails build`/`xvfb-run wails dev` → `wails3 build -tags gtk3`/`xvfb-run wails3 dev`.
- `docs/cong-nghe.md` — các đoạn khẳng định hiện trạng là Wails v2 (dòng 27, 31, 123 và đoạn N-01/X-03 nói về CLI `wails` v2): giữ nguyên làm ghi chú lịch sử nhưng gắn rõ nhãn lịch sử + trỏ sang làn `W` cho hiện trạng thật.
- `wiki/pages/kien-truc-ky-thuat.md` — dòng 54, 81, 143, mục "Binding `wailsjs` tay vs generate thật": cập nhật khớp hiện trạng sau `W-03` (`app/ui/bindings/`, `@wailsio/runtime`, `wails3`).
- Rà soát `scripts/` (chỉ có `.gitkeep`) — không có gì để sửa.

## Quyết định kỹ thuật chính

1. Không xoá nội dung lịch sử (quyết định/khó khăn đã ghi ở các hạng mục N-01/X-03/M-08...) — chỉ thêm nhãn/chỉnh câu để không đọc nhầm là hiện trạng, theo đúng FR-003.
2. Đối chiếu lệnh build/dev mới với kết quả đã verify thật ở `W-02` (`wails3 build -tags gtk3` chạy ra binary, `xvfb-run -a wails3 dev` sống ổn định >120s) — không chạy lại, chỉ copy đúng lệnh đã xác nhận.
3. Đoạn kiến trúc giao tiếp Core↔UI ở `docs/cong-nghe.md` dòng 123 (bảng tổng hợp) đổi thành mô tả Wails v3 hiện tại.

## Rủi ro / điểm cần chú ý

- `wiki/pages/kien-truc-ky-thuat.md` đã có 1 ghi chú "Cập nhật quyết định (2026-12-29...)" từ `W-01` — không sửa đoạn đó, chỉ thêm/sửa các đoạn thân bài còn lại nói sai hiện trạng.
- Đây là thay đổi tài liệu thuần, không có code/test tự động để chạy — "bằng chứng" là review lại bằng `grep` xác nhận không còn câu nào nói Wails v2 là hiện trạng.
