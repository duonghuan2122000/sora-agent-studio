# S-04 — Nút "Kiểm tra kết nối" (wiki-note, batch mode)

**Đã làm**: IPC `TestConnection(conn ModelConnection) ConnectionTestResult` — gọi `GET {baseUrl}/models`
với header xác thực (Bearer hoặc x-api-key tuỳ `authHeader`), timeout 5s. Không trả Go error cho lỗi
mạng/HTTP/timeout — mọi lỗi gói vào `ConnectionTestResult{ok, message}` để FE hiển thị trực tiếp.

**File code chính**:
- `app/core/pkg/types/types.go` — thêm `ConnectionTestResult`
- `app/ui/src/shared/types.ts` — thêm `ConnectionTestResult` (bản sao FE)
- `app/core/internal/connections/connections.go` — `Repository.TestConnection` + `testConnectionWithClient` (unexported, nhận `*http.Client` để test inject timeout ngắn)
- `app/core/internal/connections/connections_test.go` — test thành công/lỗi HTTP/timeout/base URL rỗng, dùng `httptest.NewServer`
- `app/core/app.go` — bind `App.TestConnection`
- `app/ui/wailsjs/go/main/App.{js,d.ts}` — sửa tay (không chạy `wails generate` được trong môi trường này)
- `app/ui/src/composables/useConnections.ts` — thêm `testConnection()`
- `app/ui/src/views/CaiDatView.vue` — gắn handler + hiển thị kết quả `<p class="sora-cai-dat__test-result">` ngay dưới nút (nút này đã có sẵn từ S-01, trước đó chưa có handler)
- `app/ui/src/views/CaiDatView.spec.ts` — thêm test IPC `TestConnection` + hiển thị kết quả

**Quyết định/quy tắc mới**:
- Dùng `GET /models` (chuẩn OpenAI-compatible) làm request nhẹ kiểm tra sống — cùng endpoint S-05 (`ListRemoteModels`) sẽ dùng, tránh định nghĩa 2 quy ước khác nhau cho "request nhẹ".
- `TestConnection` nhận nguyên `ModelConnection` (form data hiện tại ở FE, kể cả khi đang sửa bản ghi cũ) thay vì chỉ `id`, vì FE luôn có đủ form data tại thời điểm bấm nút và tránh round-trip load lại từ DB.
- SCSS dùng biến có sẵn `$color-accent`/`$color-warning` (không có `$color-success` trong `_variables.scss`).

**Trang wiki nên cập nhật** (khi gộp, không tự làm ở batch mode): `wiki/pages/nghiep-vu-cot-loi.md` (nếu có mục luồng S liên quan kết nối model) và `wiki/pages/kien-truc-ky-thuat.md` (mẫu IPC trả kết quả dạng `{ok, message}` thay vì chỉ throw error, dùng khi lỗi là nghiệp vụ chứ không phải lỗi hệ thống).

**Ghi chú môi trường**: `app/ui/node_modules` chưa có sẵn trong worktree này — đã chạy `npm install` cục bộ để lint/test (không commit `node_modules`).
