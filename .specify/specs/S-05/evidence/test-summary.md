# Bằng chứng test — S-05

## Go

```
cd app/core && go test ./...
```
- `sora-agent-studio/core/internal/connections` — ok (gồm 4 test mới: `TestListRemoteModelsOpenAIFormat`,
  `TestListRemoteModelsOllamaFormat`, `TestListRemoteModelsHTTPError`, `TestListRemoteModelsInvalidJSON`)
- `sora-agent-studio/core` (package main) — FAIL do `//go:embed all:frontend/dist` không tìm thấy file
  (frontend chưa build được) — **lỗi có sẵn trước khi làm S-05**, đã xác nhận bằng cách stash thay đổi
  và chạy lại `npm run build` ở `app/ui`: lỗi SCSS "Undefined mixin" trong `sora-button.scss` xảy ra y hệt
  trên code gốc (không liên quan tới S-05, không thuộc phạm vi sửa).

## FE

```
cd app/ui && npx vitest run       # 19 test files, 57 tests — pass
cd app/ui && npx vue-tsc --noEmit # không lỗi
cd app/ui && npx eslint .         # không lỗi
```

`npm run build` (và do đó `wails build`) đang lỗi từ trước do SCSS mixin thiếu ở `sora-button.scss`
— ngoài phạm vi S-05, cần hạng mục khác xử lý riêng.
