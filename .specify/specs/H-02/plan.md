# Kế hoạch triển khai: H-02 — Tiêu đề khung chat theo hội thoại đang mở

**Chế độ**: gọn (FE, 1 làn, 1h)

## File thêm/sửa

- `app/ui/src/views/HoiDapView.vue`:
  - Lấy thêm `historyItems` từ `useConversationHistory()` (đã có sẵn, chứa `Conversation[]` với `title`).
  - `computed conversationTitle`: tìm trong `historyItems` phần tử có `id === conversationId.value`, lấy `.title`; không tìm thấy (hội thoại mới chưa lưu) → `'Phiên hỏi đáp mới'`.
  - Thay `<div class="sora-hoi-dap__title">Tóm tắt báo cáo Q4</div>` (hard-code) bằng `{{ conversationTitle }}`.
- `app/ui/src/views/HoiDapView.spec.ts`: test mở hội thoại từ lịch sử → tiêu đề đúng; test phiên mới gửi câu hỏi đầu tiên → tiêu đề đổi theo title vừa tạo (dựa vào `loadHistory` đã được gọi lại sau khi tạo hội thoại mới, theo code hiện có).

## Quyết định kỹ thuật

- Không thêm state/API mới — `historyItems` đã có sẵn trong `useConversationHistory` (module-level singleton, đã `loadHistory()` ở `onMounted` và sau khi tạo hội thoại mới).

## Rủi ro

- Không có — chỉ đổi 1 binding hiển thị, không đổi luồng dữ liệu.
