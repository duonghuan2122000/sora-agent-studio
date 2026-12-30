# Test case: RM-01 — Gỡ bỏ tính năng Chỉ số nổi bật

## T001/T002 — BE (`app/core`)

- Xóa `internal/analysis/highlight.go` + `highlight_test.go`, hàm `AnalyzeHighlights` khỏi `app.go`, `HighlightCard`/`HighlightResult` khỏi `pkg/types/types.go`.
- `go build -tags gtk3 ./internal/... ./pkg/...` — qua, không lỗi.
- `go test -tags gtk3 $(go list ./... | grep -v '^sora-agent-studio/core$')` — toàn bộ `ok`, không còn gói `internal/analysis` chứa test highlight.
- `go build -tags gtk3 ./...` (sau khi `npm run build` dựng `frontend/dist`) — chỉ còn lỗi pkg-config GTK3/WebKit2GTK (giới hạn môi trường cloud đã biết, không liên quan thay đổi này); không còn lỗi biên dịch nào khác. **PASS**

## T003/T004/T005 — FE (`app/ui`)

- Xóa `useHighlights.ts`/`useHighlights.spec.ts`, `useInsightPanel.ts`, mirror `HighlightCard`/`HighlightResult` khỏi `shared/types.ts`.
- `HoiDapView.vue`: gỡ nút header "Chỉ số nổi bật", nút "Xem chỉ số nổi bật →" trong bong bóng chat, nhánh hiển thị highlight cards trong panel bên phải; panel giờ chỉ mở khi `filePanelIndex !== null` (xem nội dung file qua file chip, V-05/V-07); gỡ CSS orphan (`insight-toggle`, `insight-meta/auto/refresh/card*/bars/bar`).
- `HoiDapView.spec.ts`: xóa 3 test gắn với tính năng highlight (toggle header, link "Xem chỉ số nổi bật", panel dùng chung file/highlight); 2 test resize panel (V-07) đổi cách mở panel sang qua file chip thay vì nút toggle đã gỡ — hành vi resize không đổi.
- `grep -rn "Highlight|useHighlights|useInsightPanel" app/core app/ui/src` → rỗng. **PASS**
- `vitest run` toàn bộ: 161/161 pass (giảm từ 166 do xóa 3 test riêng của tính năng highlight đã gỡ, các test khác không đổi hành vi). **PASS**
- `vue-tsc --noEmit`: qua, không lỗi. **PASS**
- `eslint .`: 0 lỗi, chỉ còn 3 cảnh báo `vue/no-v-html` có từ trước, không liên quan. **PASS**

## T006 — Xác nhận trực quan

- Chụp `evidence/result.png`: màn Hỏi đáp mặc định — không còn nút "Chỉ số nổi bật" ở header. Môi trường cloud không có BE Go thật đứng cùng FE độc lập (`npm run dev`) nên không mở được hội thoại/file thật để chụp panel file-chip đang mở; hành vi mở panel qua file chip và resize đã được xác nhận đầy đủ qua test tự động (161/161, gồm 2 test resize V-07 đổi cách mở panel sang file chip).

```
=== vitest run
 Test Files  29 passed (29)
      Tests  161 passed (161)
```

**Pass/Fail tổng thể**: PASS
