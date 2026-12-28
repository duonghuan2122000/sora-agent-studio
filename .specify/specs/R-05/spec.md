# Đặc tả tính năng: Rà soát UI Hỏi đáp so prototype

**Mã PBI**: R-05
**Hạng mục lộ trình**: R-05
**Ngày tạo**: 2026-12-28
**Trạng thái**: Hoàn tất rà soát

## Mô tả tổng quan

Rà soát `HoiDapView.vue` (và các component `sora-*` nó dùng) so khớp bằng mắt với `prototype/Main.dc.html`, sửa các sai khác cụ thể về màu/khoảng cách/bố cục. Không đổi logic nghiệp vụ, không đổi props/API component dùng chung.

## Phương pháp rà soát

- Đọc trực tiếp `prototype/Main.dc.html` (file local có thật trong repo, không cần nguồn thay thế) và `app/ui/src/views/HoiDapView.vue` + các component liên quan (`AppShell.vue`, `ContextUsageBadge.vue`, `ProcessingSteps.vue`, `sora-button`, `sora-select`).
- Thử dùng `agent-browser` (qua `npx agent-browser`) để chụp ảnh `HoiDapView` chạy bằng `npm run dev` (Vite, không có backend Wails thật). Trang tải được nhưng `HoiDapView` ném lỗi runtime ngay khi mount vì gọi các hàm IPC (`window.go.*` từ `wailsjs/go/main/App`, dùng trong `useConnections`, `ListConversations`...) không tồn tại ngoài runtime Wails thật — đây là giới hạn môi trường đã ghi ở `wiki/pages/moi-truong-thi-cong.md` (cloud không có Wails backend/GUI thật), không phải lỗi của `agent-browser`. Ảnh chụp chỉ thấy được sidebar điều hướng của `AppShell`, phần nội dung `HoiDapView` trắng do lỗi. Evidence: `.specify/specs/R-05/evidence/hoidap-devserver.png` + `.specify/specs/R-05/evidence/console.log`.
- Vì không dựng được Wails backend thật trong môi trường cloud (không GUI, không build Windows/macOS), chuyển sang đối chiếu kỹ bằng đọc code: so từng khối markup/style trong `HoiDapView.vue` với `Main.dc.html` (màu dùng biến `v.$color-*` ánh xạ từ biến CSS prototype `--accent/--success/--border/...` đã chốt ở N-05, spacing dùng `v.$space-*` ánh xạ từ các giá trị px cụ thể trong prototype).

## Kết luận rà soát

**Đã rà soát kỹ, không phát hiện sai khác đáng kể nào cần sửa trong phạm vi R-05.**

Chi tiết từng phần đã đối chiếu:

1. **Sidebar nav + logo** (`AppShell.vue`): khớp prototype — logo 28×28 bo góc `--radius`, tên "Sora Agent", 2 mục điều hướng Hỏi đáp/Cài đặt, mục active có nền `--accent-soft`/chữ `--accent`. (Mục "Plugin" trong prototype không có route tương ứng — nằm ngoài phạm vi R-05, đã có trong lộ trình các hạng mục khác nếu cần.)
2. **Sidebar phụ của `HoiDapView`** (file trong phiên, lịch sử hội thoại, user footer): khớp bố cục prototype — nhãn section viết hoa, khoảng cách `space-*`, item lịch sử active có nền `accent-soft`/chữ đậm, footer user có avatar tròn + tên, border-top ngăn cách. Việc tách `AppShell` (logo+nav) và sidebar phụ của view thành 2 cột riêng (thay vì 1 `aside` gộp như prototype) là quyết định kiến trúc đã chốt từ R-01/R-02 (tách sidebar lịch sử hội thoại thật) — không thuộc phạm vi "sai khác hình ảnh" của R-05.
3. **Header** (`__header`, `ContextUsageBadge`): tiêu đề hội thoại, badge context-usage (icon đồng hồ cát + progress bar + nhãn "X/Y token"), nút "Chỉ số nổi bật" đổi trạng thái active (viền/nền/chữ theo accent), `sora-select` chọn model — đều khớp prototype về thứ tự, icon, màu sắc. Nút test kéo-thả (`title="Minh hoạ..."`) trong prototype là control debug riêng của artifact, không phải UI thật — đúng là không có trong code, không phải thiếu sót.
4. **Khung chat**: `sora-chat-bubble` (bong bóng user bo góc nhọn-ngoài, bong bóng assistant bo góc nhọn-trong) khớp prototype; `ProcessingSteps` (khối "Đã xử lý qua N bước" / "Đang xử lý…", icon done/doing/pending, chevron xoay khi mở/đóng) khớp màu, bo góc, khoảng cách với khối tương ứng trong prototype; `sora-chat-error-card` khớp 2 state lỗi (mạng/không xác định) về màu `--danger`, icon, nút Thử lại.
5. **Panel "Chỉ số nổi bật"**: header + nút đóng, dòng "AI tự động tạo" + nút "Phân tích lại", card chỉ số (nhãn/giá trị/delta) khớp màu & bo góc prototype. Card "Chi phí theo tháng" (biểu đồ cột) trong prototype là dữ liệu mẫu minh hoạ cho artboard — thực tế hiển thị theo `highlightCards` thật từ `useHighlights` (A-06), nên không bắt buộc render đúng y hệt biểu đồ cột mẫu; đây là khác biệt nghiệp vụ (dữ liệu thật thay mock) đã chốt ở A-06, không phải lỗi UI của R-05.
6. **Thanh nhập liệu**: textarea placeholder, nút đính kèm, nút gửi khớp prototype về kích thước/bo góc/màu. `sora-select` chọn file ngữ cảnh câu hỏi là bổ sung nghiệp vụ từ A-05 (prototype không có ô này vì chưa có luồng "chọn file làm ngữ cảnh"), không phải sai khác cần sửa.

## Ghi chú (không sửa, không ảnh hưởng hình ảnh)

- CSS `.sora-hoi-dap__insight-bars` / `.sora-hoi-dap__insight-bar` trong `HoiDapView.vue` không còn được dùng trong template (panel chỉ số nổi bật hiện render dữ liệu thật qua `highlightCards`, không còn khối biểu đồ cột mẫu). Đây là dead code, không gây sai khác hình ảnh nào (không render ra DOM) nên không thuộc phạm vi "sửa sai khác hình ảnh" của R-05 — ghi nhận để dọn ở lần sau nếu cần.

## Giả định

- `prototype/Main.dc.html` là file local có thật trong repo tại thời điểm thi công, dùng trực tiếp làm nguồn so sánh (không cần nguồn thay thế).
- Không dựng được `xvfb-run wails dev` đầy đủ trong phiên này (không có Go binary/Wails backend build sẵn trong worktree để chạy kèm); dùng `npm run dev` (Vite only) + `agent-browser` để thử chụp ảnh, và khi bị chặn bởi lỗi IPC thật, chuyển sang đối chiếu code — xem mục "Phương pháp rà soát".

## Ngoài phạm vi

- Không đổi màu sắc nền tảng (biến `v.$color-*`), vì đó là hợp đồng dùng chung toàn app đã chốt ở N-05.
- Không thêm nút "Plugin" vào `AppShell` (không nằm trong R-05, R-06 hoặc hạng mục khác phụ trách nếu cần).
- Không dọn CSS chết `insight-bars`/`insight-bar` (không ảnh hưởng hình ảnh, ngoài phạm vi "sai khác hình ảnh" của hạng mục).
