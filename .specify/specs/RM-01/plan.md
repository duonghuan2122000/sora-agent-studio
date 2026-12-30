# Kế hoạch: RM-01 — Gỡ bỏ tính năng Chỉ số nổi bật

## File sẽ xóa hoàn toàn

- `app/core/internal/analysis/highlight.go`, `highlight_test.go`
- `app/ui/src/composables/useHighlights.ts`, `useHighlights.spec.ts`
- `app/ui/src/composables/useInsightPanel.ts` (chỉ dùng cho visibility panel highlight, không còn ai dùng sau khi gỡ)

## File sẽ sửa

- `app/core/app.go`: xóa hàm `AnalyzeHighlights` (không đụng import `analysis`/`llm` vì vẫn dùng ở chỗ khác trong file).
- `app/core/pkg/types/types.go`: xóa `HighlightCard`, `HighlightResult`.
- `app/ui/src/shared/types.ts`: xóa mirror `HighlightCard`, `HighlightResult`.
- `app/ui/src/views/HoiDapView.vue`:
  - Xóa import `useHighlights`, `useInsightPanel`; xóa biến `highlightCards/highlightsLoading/highlightsError/analyzeHighlights`, `insightVisible/toggleInsight/hideInsight/showInsight`.
  - Xóa hàm `excelFile`, `refreshHighlights`, `showInsightPanel`, `toggleInsightPanel`.
  - Xóa nút header "Chỉ số nổi bật" (`sora-hoi-dap__insight-toggle`).
  - Xóa nút "Xem chỉ số nổi bật →" trong bong bóng chat (gọi `showInsightPanel`).
  - `openFilePanel`: bỏ lời gọi `hideInsight()` (không còn gì để ẩn).
  - `<aside v-if="insightVisible || filePanelIndex !== null">` → `<aside v-if="filePanelIndex !== null">` (panel giờ chỉ phục vụ xem file, V-05/V-07).
  - Xóa toàn bộ `<template v-else>` (khối hiển thị highlight cards) trong aside — panel giờ chỉ còn nhánh `v-if="filePanelIndex !== null"` nên bỏ luôn cặp `template v-if/v-else`, chỉ giữ nội dung nhánh file.
  - Giữ nguyên CSS `.sora-hoi-dap__insight*` dùng chung cho panel/resize (không xóa, kể cả các class không còn tham chiếu trực tiếp từ bỏ code — nếu không class nào khác dùng thì có thể gỡ phần CSS riêng của card/meta/refresh, xem lúc implement).
- `app/ui/src/views/HoiDapView.spec.ts`: xóa mock/test liên quan `AnalyzeHighlights`, `useHighlights`, nút "Chỉ số nổi bật".

## Quyết định kỹ thuật

- Không đổi hợp đồng IPC nào khác, không đụng BE route/migration khác.
- Panel bên phải (`aside.sora-hoi-dap__insight`) tiếp tục dùng đúng cấu trúc/resize cũ, chỉ thu hẹp điều kiện hiển thị còn 1 nhánh (file panel) — không tách component mới, giữ tối giản.
- Không cần migration DB — tính năng này không có bảng riêng, dữ liệu chỉ tồn tại tạm trong state FE.
- Bindings Wails không cần regenerate lại nếu không đổi `App.go` method signature khác ngoài xóa hẳn `AnalyzeHighlights` — vẫn cần chạy `wails3 generate bindings` để bindings FE không còn khai báo hàm đã xóa (tránh lệch), xóa `bindings/` cũ trước khi build để không để sót.

## Rủi ro

- Quên xóa hết tham chiếu còn sót (CSS orphan không sao, nhưng code orphan phải xóa hết) → chạy `grep -rn "Highlight\|useHighlights\|useInsightPanel" app/core app/ui/src` sau khi sửa để xác nhận sạch.
- Test cũ trong `HoiDapView.spec.ts` có thể còn mock `GetConversation`/`AnalyzeHighlights` lẫn lộn → đọc kỹ từng test trước khi xóa, chỉ xóa đúng phần liên quan highlight.
