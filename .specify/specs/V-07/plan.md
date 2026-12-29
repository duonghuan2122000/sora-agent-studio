# Kế hoạch triển khai: V-07 — Resize width panel xem file

**Chế độ**: gọn (FE, 1 làn, 2h)

## File thêm/sửa

- `app/ui/src/views/HoiDapView.vue`:
  - Thêm `insightWidth = ref(300)` (px, giữ trong phiên — không persist), hằng `INSIGHT_MIN_WIDTH = 240`, `INSIGHT_MAX_WIDTH = 640`.
  - Thêm 1 `div.sora-hoi-dap__insight-resize-handle` ngay trong `<aside class="sora-hoi-dap__insight">`, ở cạnh trái (`position: absolute; left: 0`), xử lý `mousedown` → gắn `mousemove`/`mouseup` lên `window` (gỡ ở `mouseup`), tính width mới từ `startWidth - (event.clientX - startX)` (kéo trái = rộng ra vì panel nằm bên phải), `Math.min(Math.max(..., MIN), MAX)`.
  - `aside` bind `:style="{ width: insightWidth + 'px' }"`; CSS bỏ `width: 300px; flex: 0 0 300px;` cố định, thay bằng `flex: 0 0 auto; position: relative;` (để chứa handle định vị absolute), `min-width`/`max-width` theo đúng 2 hằng trên (phòng trường hợp JS chưa chạy kịp).
- `app/ui/src/views/HoiDapView.spec.ts`: test kéo handle (giả lập `mousedown`/`mousemove`/`mouseup` qua `window.dispatchEvent`) → width đổi đúng, giới hạn đúng min/max, giữ nguyên qua lần đóng/mở panel khác trong cùng phiên.

## Quyết định kỹ thuật

- Không dùng thư viện resize ngoài (`vue-resizable`...) — chỉ vài dòng xử lý `mousedown`/`mousemove`/`mouseup` thuần, đã có pattern tương tự (drag overlay `useFileDragOverlay`) nhưng đơn giản hơn nhiều, không cần composable riêng cho 1 chỗ dùng.
- State `insightWidth` là 1 `ref` cấp component (không phải composable/Pinia) — đúng theo yêu cầu "không cần lưu qua lần mở app sau", sống hết vòng đời component là đủ (giữ đúng trong phiên theo spec).
- Giới hạn min/max cứng (240/640px) — đơn giản, đủ dùng, không cần cấu hình.

## Rủi ro

- Phải gỡ listener `mousemove`/`mouseup` đúng lúc `mouseup` (tránh rò rỉ nếu người dùng thả chuột ngoài phạm vi panel) — gắn trên `window`, không phải trên handle, để vẫn bắt được `mouseup` dù chuột đã rời khỏi handle lúc đang kéo.
