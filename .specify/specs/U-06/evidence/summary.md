# Bằng chứng: U-06 — IPC kiểm tra cập nhật

## File thêm/sửa

- `app/core/pkg/types/types.go` — `UpdateCheckResult{Available, Version, DownloadURL}`.
- `app/core/pkg/events/events.go` — `UpdateAvailable = "update:available"`.
- `app/core/update.go` — hàm thuần `mapUpdateCheck(rel, err) (UpdateCheckResult, shouldEmit, error)`.
- `app/core/app.go` — method `CheckForUpdate()`: gọi `a.app.Updater.Check(ctx)`, map qua `mapUpdateCheck`, emit `events.UpdateAvailable` khi có bản mới.
- `app/ui/src/shared/{types.ts,events.ts}` — `UpdateCheckResult`, `UPDATE_AVAILABLE`.
- `app/ui/bindings/` — sinh lại qua `wails3 generate bindings -f "-tags gtk3" -ts -i -d "../ui/bindings"` (19 Methods, 12 Models — thêm `CheckForUpdate`/`UpdateCheckResult` so với 18/11 trước đó).

## T004 — `go test -tags gtk3 -run TestMapUpdateCheck ./... -v`

```
=== RUN   TestMapUpdateCheck_CoBanMoi
--- PASS: TestMapUpdateCheck_CoBanMoi (0.00s)
=== RUN   TestMapUpdateCheck_KhongCoBanMoi
--- PASS: TestMapUpdateCheck_KhongCoBanMoi (0.00s)
=== RUN   TestMapUpdateCheck_Loi_KhongCrash
--- PASS: TestMapUpdateCheck_Loi_KhongCrash (0.00s)
PASS
```

**SC-003 đạt**: có bản mới → `Available=true` kèm đúng version/link; không có bản mới → `Available=false`, `shouldEmit=false`; lỗi → trả lỗi, `shouldEmit=false`, không crash.

## T008 — `app/core`

```
go build ./...               → không lỗi
go test -tags gtk3 ./...     → tất cả package ok
go vet -tags gtk3 ./...      → không lỗi
```

**SC-001 đạt**.

## T009 — `app/ui`

```
npx vue-tsc --noEmit  → không lỗi
npx eslint .           → 0 lỗi (1 warning pre-existing, không liên quan: vue/no-v-html ở HoiDapView.vue)
npx vitest run         → 127/127 pass (26 test file)
```

**SC-002 đạt**. Không có test cũ nào bị phá vỡ bởi việc sinh lại binding.

## FR → kết quả

- FR-001 (method IPC `CheckForUpdate`): `app.go`, bind qua `wails3 generate bindings` → `CheckForUpdate()` xuất hiện trong `app/ui/bindings/sora-agent-studio/core/app.ts`.
- FR-002 (event kèm version + link khi có bản mới): `mapUpdateCheck` lấy `DownloadURL` từ `rel.Metadata["github.asset.url"]` (do provider GitHub set — xem `U-04`/`U-05`), `CheckForUpdate()` emit `events.UpdateAvailable` khi `shouldEmit=true`.
- FR-003 (không emit khi không có bản mới): `TestMapUpdateCheck_KhongCoBanMoi` xác nhận `shouldEmit=false`.
- FR-004 (lỗi không crash): `TestMapUpdateCheck_Loi_KhongCrash`; `CheckForUpdate()` cũng check nil `a.app`/`a.app.Updater` trước khi gọi, trả lỗi rõ ràng thay vì panic.
- FR-005 (hợp đồng đồng thời Go+TS): `types.go`/`types.ts`, `events.go`/`events.ts` đã thêm song song.
