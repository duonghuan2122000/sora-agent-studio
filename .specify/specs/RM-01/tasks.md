# Tasks: RM-01 — Gỡ bỏ tính năng Chỉ số nổi bật

- [X] T001 Xóa `app/core/internal/analysis/highlight.go` + `highlight_test.go`; xóa hàm `AnalyzeHighlights` khỏi `app/core/app.go`; xóa `HighlightCard`/`HighlightResult` khỏi `app/core/pkg/types/types.go`
- [X] T002 `go build -tags gtk3 ./internal/... ./pkg/...` và `go test -tags gtk3 $(go list ./... | grep -v '^sora-agent-studio/core$')` qua, không còn tham chiếu `Highlight`/`AnalyzeHighlights` trong `app/core`
- [X] T003 [P] Xóa `app/ui/src/composables/useHighlights.ts` + `useHighlights.spec.ts`, `app/ui/src/composables/useInsightPanel.ts`; xóa mirror `HighlightCard`/`HighlightResult` khỏi `app/ui/src/shared/types.ts`
- [X] T004 Sửa `app/ui/src/views/HoiDapView.vue`: gỡ import/biến/hàm liên quan highlight+insight-panel-visibility (xem plan.md), đổi điều kiện `<aside>` còn `filePanelIndex !== null`, xóa nhánh `v-else` hiển thị highlight cards, xóa nút header + nút "Xem chỉ số nổi bật →"
- [X] T005 [P] Sửa `app/ui/src/views/HoiDapView.spec.ts`: xóa mock/test liên quan `AnalyzeHighlights`/`useHighlights`/nút "Chỉ số nổi bật"; đảm bảo test mở file chip (panel bên phải, V-05/V-07) vẫn còn và pass
- [X] T006 Chạy `vitest run`, `vue-tsc --noEmit`, `eslint .`; `grep -rn "Highlight\|useHighlights\|useInsightPanel" app/core app/ui/src` phải rỗng (trừ comment/CSS class chung nếu còn); xác nhận trực quan bằng `agent-browser` (mở file chip vẫn hiện đúng panel, không còn nút "Chỉ số nổi bật" ở đâu); ghi `.specify/specs/RM-01/evidence/testcases.md`
