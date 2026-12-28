# Kế hoạch triển khai: R-05

- File rà soát: `app/ui/src/views/HoiDapView.vue`, `app/ui/src/components/AppShell.vue`, `app/ui/src/components/ContextUsageBadge.vue`, `app/ui/src/components/ProcessingSteps.vue`.
- File so sánh: `prototype/Main.dc.html` (có thật trong repo).
- Quyết định kỹ thuật chính: thử dựng môi trường trực quan bằng `npm run dev` (Vite) + `agent-browser` (qua `npx`) trước; khi bị chặn do thiếu Wails backend IPC thật, chuyển sang đối chiếu trực tiếp mã nguồn (markup + SCSS so với style inline trong prototype), không cố giả lập IPC.
- Kết quả: không tìm thấy sai khác màu/khoảng cách/bố cục đáng kể cần sửa trong phạm vi HoiDapView — mọi khác biệt với prototype đều là quyết định kiến trúc/nghiệp vụ đã chốt ở các hạng mục trước (N-05 token màu, R-01/R-02 tách sidebar lịch sử, A-05/A-06 bổ sung chọn file ngữ cảnh + chỉ số thật). Chi tiết: xem `spec.md`.
- Không sửa code (không có thay đổi markup/SCSS nào được áp dụng vì không có sai khác cần sửa).
- Rủi ro/BR liên quan: BR về hiển thị đúng UI Hỏi đáp (xem mục liên quan `docs/nghiep-vu.md`) — không bị ảnh hưởng vì không thay đổi hành vi/giao diện.
- `--batch`: không sửa `docs/lo-trinh.md`/`wiki/`, chỉ ghi `wiki-note.md`.
