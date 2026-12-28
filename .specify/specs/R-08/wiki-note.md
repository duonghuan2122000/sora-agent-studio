# Wiki note: R-08 — Hiển thị markdown trong câu trả lời AI

- Đã làm: `HoiDapView.vue` giờ render markdown thật (bold/list/heading/code) cho tin nhắn
  `role === 'assistant'` qua `v-html`; tin nhắn user vẫn text thuần. Nhánh `m.markdownFile`
  (xem file .md gốc, D-05) giữ nguyên `<pre>`, không đổi.
- File code chính: `app/ui/src/views/HoiDapView.vue` (hàm `renderMarkdown`, SCSS
  `.sora-hoi-dap__markdown`), `app/ui/package.json` (+`marked`, `+dompurify`).
- Quyết định/quy tắc mới: thư viện markdown chuẩn cho `app/ui` từ nay là `marked` +
  `dompurify` (sanitize bắt buộc trước mọi `v-html` render nội dung từ LLM) — nên dùng lại
  cặp này nếu có chỗ khác cần render markdown AI trả về, không thêm thư viện markdown khác.
- Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (bổ sung quy ước render
  markdown an toàn ở UI — `marked` + `dompurify`, luôn sanitize trước `v-html`).
- Ghi nhận: test có sẵn `HoiDapView.spec.ts > "hiện panel Chỉ số nổi bật..."` đang fail từ
  trước (đã xác nhận bằng `git stash` trước khi sửa) — không liên quan R-08, do mock
  `sendMessageMock.mockResolvedValue(reply)` sai hình dạng (thiếu bọc `{ message, contextUsage }`)
  so với cách `useChat.ts` đọc `reply.message`. Không sửa trong PR này vì ngoài phạm vi.
