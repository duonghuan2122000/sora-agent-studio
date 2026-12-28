# Wiki note: R-09

- Đã làm: Sửa bug streaming không hiện dần trên app thật. BE (`llm.ChatStream` +
  `app.SendMessage`) đã đúng — đọc SSE, emit `chat:stream-chunk` ngay theo từng dòng, không gộp.
  Nguyên nhân thật ở FE `useChat.ts`: mutate nội dung chunk lên một biến closure object thường
  (`streamingMessage`) thay vì qua `messages.value[index]` (proxy reactive của Vue) → Vue không
  track/trigger, DOM không vẽ lại theo từng chunk, chỉ nhảy 1 lần khi `SendMessage` resolve.
- File code chính: `app/ui/src/composables/useChat.ts` (đổi `streamingMessage` → `streamingIndex`
  trỏ vào `messages.value`).
- Quyết định/quy tắc mới: khi cần một "bong bóng tạm" cộng dồn dữ liệu trong `messages.value`
  (hoặc bất kỳ mảng reactive nào của Vue 3), luôn mutate qua chỉ số trong mảng reactive
  (`messages.value[i].x = ...`), không giữ biến closure trỏ object thường rồi mutate trực tiếp —
  dù dữ liệu trong bộ nhớ vẫn đúng, Vue sẽ không kích hoạt re-render theo từng lần mutate.
- Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (mục quy ước Vue reactivity khi
  dùng event streaming/IPC dồn dần nội dung) và `wiki/pages/nghiep-vu.md`/log tiến độ tại
  `wiki/pages/lo-trinh-va-lan.md` (R-09 đã xong, nguyên nhân là FE reactivity chứ không phải BE).
