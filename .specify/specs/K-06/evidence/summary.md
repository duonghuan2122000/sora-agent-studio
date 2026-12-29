# Bằng chứng: K-06 — Hiện khối nội dung đã crawl trong Hỏi đáp

## File sửa

- `app/core/pkg/types/types.go`: `CrawledPage{URL,Title,Content}`, `ChatReply.CrawledPage *CrawledPage` (`omitempty`).
- `app/ui/src/shared/types.ts`: mirror `CrawledPage` + `ChatReply.crawledPage?`.
- `app/ui/bindings/`: regenerate qua `wails3 generate bindings -f '-tags gtk3' -clean=true -ts -i -d ../ui/bindings` (diff chỉ thêm model `CrawledPage` + field, xác nhận qua `git diff --stat`).
- `app/core/app.go`: `buildURLContextMessages` trả thêm `*types.CrawledPage{URL, Title, Content: md}`; `SendMessage` gán vào `reply.CrawledPage`.
- `app/core/app_test.go`: assert `reply.CrawledPage` trong test K-05 `TestSendMessageWithURL_CrawlThanhCong_DuaVaoThamKhao` đã có.
- `app/ui/src/composables/useChat.ts`: `ChatMessage.crawledPage?`, gắn `reply.crawledPage ?? undefined` khi splice message (binding v3 gõ kiểu `T | null`, theo đúng quy ước null-safety đã chốt ở `W-03`).
- `app/ui/src/views/HoiDapView.vue`: nhánh `v-else-if="m.crawledPage"` — label "Nội dung đã lấy từ `<url>`" + tái dùng `sora-tabs`/`markdownViewMode(i)`/`sora-markdown-preview` y hệt khối `markdownFile`; SCSS `.sora-hoi-dap__crawled-label`.
- `app/ui/src/views/HoiDapView.spec.ts`: 2 test mới (T007).

## Test case (T007)

```
câu trả lời kèm crawledPage → hiện khối nội dung đã lấy từ URL, toggle preview/mã nguồn (K-06)
câu trả lời không có crawledPage → không hiện khối nội dung crawl (K-06)
```

Kết quả: `vitest run src/views/HoiDapView.spec.ts` → 29/29 pass; `vitest run` toàn repo → 145/145 pass.

## T008 — build/lint/type-check

```
go build -tags gtk3 ./...                                     → không lỗi
go test -tags gtk3 ./...                                      → toàn bộ PASS (gồm K-05 cũ đã cập nhật assert CrawledPage)
go vet -tags gtk3 ./...                                        → không lỗi
golangci-lint run --build-tags gtk3 . ./internal/webcrawl/...  → 0 issues
vue-tsc --noEmit                                               → sạch
eslint .                                                        → 0 lỗi (2 warning vue/no-v-html cũ, không đổi)
vitest run                                                      → 145/145 pass
```

**SC-001/SC-002 đạt**.

## FR → kết quả

- FR-001/FR-002 (khối hiện + toggle render/mã nguồn): test "hiện khối nội dung đã lấy từ URL, toggle preview/mã nguồn".
- FR-003 (không crawl → không hiện khối): test "không hiện khối nội dung crawl".
- FR-004 (toggle độc lập giữa các khối): tái dùng nguyên `markdownViewModes` theo index đã kiểm chứng độc lập ở `V-03`; một message không bao giờ có đồng thời `markdownFile` và `crawledPage` nên không có xung đột state.
