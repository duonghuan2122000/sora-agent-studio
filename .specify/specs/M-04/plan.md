# Kế hoạch triển khai: M-04

## File thêm/sửa

- `app/ui/src/composables/useInsightPanel.ts` (mới): composable `ref<boolean>` + `toggle()`/`show()`/`hide()`.
- `app/ui/src/views/HoiDapView.vue` (sửa): import composable; thêm nút toggle header (`sora-hoi-dap__insight-toggle`); thêm `<aside class="sora-hoi-dap__insight">` render theo `insightVisible` với nút đóng, nhãn "AI tự động tạo" + nút "Phân tích lại", 3 card mock (số liệu, biểu đồ cột, nguồn dữ liệu — copy nguyên văn số liệu mock từ `prototype/Main.dc.html`); thêm link "Xem chỉ số nổi bật →" vào bong bóng trả lời thứ 2 trong mảng `messages` (render có điều kiện `role === 'assistant'`).
- `app/ui/src/views/HoiDapView.spec.ts` (sửa): thêm test toggle + test link trong câu trả lời + test mặc định ẩn.

## Quyết định kỹ thuật

- Dùng composable `ref` thay Pinia: project chưa có dependency `pinia`, thêm chỉ để toggle 1 boolean là dư thừa (nguyên tắc tối giản) — composable vẫn đáp ứng đúng câu chữ "Pinia/composable cục bộ của view" trong lộ trình.
- Không dùng component `sora-*` riêng cho panel/card — panel đặc thù cho view này, style trực tiếp trong `<style scoped>` của `HoiDapView.vue` theo BEM `sora-hoi-dap__insight*`, nhất quán với phần còn lại của view (không có component library ngoài).
- Nút "Phân tích lại" không gắn handler (ngoài phạm vi, A-06 nối sau) — chỉ render UI tĩnh.

## Rủi ro / BR liên quan

- Không có BR cụ thể trong `docs/nghiep-vu.md` nhắc tên "chỉ số nổi bật" (tính năng Excel-insight thuộc A-06 ở lộ trình, M-04 chỉ là khung UI ẩn/hiện) — không cần sửa `docs/nghiep-vu.md`.
- Rủi ro nhỏ: nếu sau này đổi `messages` thành danh sách động, vị trí link phải theo đúng message cụ thể có nguồn Excel — tạm gắn cố định vào message id 2 (đã có sẵn trong mock).
