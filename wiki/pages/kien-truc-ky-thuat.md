---
title: Kiến trúc & quy ước kỹ thuật
date: 2026-12-27
tags: [kien-truc, wails, quy-uoc]
sources: [cong-nghe.md]
---

# Kiến trúc & quy ước kỹ thuật

Nền tảng app: **Wails (Go + Vue)** — Go biên dịch thành binary native, Vue chạy trong webview hệ điều hành (không bundle Chromium như Electron). Go đảm nhiệm toàn bộ **core logic** (đọc/convert file, xử lý LLM, DB, business rule); Vue đảm nhiệm toàn bộ **UI**.

Mục tiêu sản phẩm là Windows/macOS/Linux, nhưng môi trường thi công/test (cloud) chỉ có Linux — xem [[moi-truong-thi-cong]].

## Tách biệt Core (Go) ↔ UI (Vue) qua method binding của Wails

Nguyên tắc bắt buộc: **UI không chứa business logic**, Core không biết cách dữ liệu được hiển thị.

> **Đính chính thuật ngữ (2026-12-28)**: trước đây gọi cơ chế này là "IPC chuẩn" — dễ hiểu nhầm là một lớp IPC/RPC tự viết thêm. Thực tế project **không tự tạo lớp IPC nào**: toàn bộ giao tiếp Core↔UI dùng đúng **cơ chế method binding gốc của Wails v2**, bind trực tiếp method trên struct `App` (`app/core/app.go`, theo pattern `Greet` có sẵn từ scaffold). "IPC" vẫn dùng rải rác trong `docs/lo-trinh.md` như cách gọi tắt quen thuộc cho "method bind qua Wails", không phải tên một cơ chế riêng.
>
> Trang `wails.io/features/bindings/methods/` hiện là tài liệu **Wails v3** (còn alpha) với khái niệm **"Services"**: mỗi domain logic là một struct Go riêng, đăng ký qua `application.NewService(...)`, CLI `wails3 generate bindings` sinh binding TypeScript riêng cho từng service — khác hẳn mô hình v2 (một struct `App` duy nhất chứa mọi method bind, như project đang dùng). Project **giữ nguyên Wails v2**, không nâng cấp v3: đổi mô hình này sẽ phải tách lại toàn bộ method đã có (`connections`, `history`, `settings`...) thành Service riêng, và CLI `wails3` không có sẵn trong môi trường cloud này để generate binding — rủi ro/chi phí cao hơn lợi ích ở giai đoạn hiện tại.
- Core expose **bounded methods** trực tiếp trên struct `App`, qua binding gốc của Wails v2 — đây là hợp đồng giao tiếp chuẩn, không phải một lớp IPC tự viết. UI gọi như hàm async bình thường, không chạm trực tiếp DB/filesystem/LLM API.
- Kiểu dữ liệu qua IPC phải có struct Go rõ ràng + type TypeScript tương ứng.
- Event bất đồng bộ Core → UI (tiến trình convert, streaming câu trả lời...) dùng **event emit/listen** của Wails (`runtime.EventsEmit`/`EventsOn`), không polling.
- **Không hard-code tên event dạng chuỗi.** Định nghĩa tập trung:
  - Go: `app/core/pkg/events/events.go`
  - TypeScript: `app/ui/src/shared/events.ts`
  - Mọi nơi emit/listen phải import hằng số từ 2 file này, không viết literal string.

## Const/enum/type/struct dùng chung

Tập trung vào một file mỗi phía, không định nghĩa lặp một khái niệm dùng ≥2 nơi:

- Go: `app/core/pkg/types/types.go` (struct request/response IPC, enum trạng thái, const nghiệp vụ dùng chung).
- TypeScript: `app/ui/src/shared/types.ts` (type/interface tương ứng 1-1 với struct Go).
- File `events` (trên) và file `types` (đây) **tách biệt**, không gộp.

## Cấu trúc thư mục dự kiến

```
app/
├── core/         # Core: Go (Wails backend)
│   ├── internal/ # business logic, không export
│   └── pkg/      # method bind cho frontend (IPC contract): events/, types/
└── ui/           # UI: Vue (Wails frontend)
    ├── src/
    │   ├── components/   # UI controls thuần, tự build
    │   ├── views/
    │   ├── styles/       # SCSS theo BEM
    │   └── shared/       # events.ts, types.ts — hợp đồng dùng chung với core
```

Hiện trạng sau N-01: `app/core` là Go module `sora-agent-studio/core` chứa `wails.json`, `main.go`, `app.go`, `build/` (icon, cấu hình nền tảng); `frontend:dir` trỏ `../ui`. `app/ui` là Vue 3 + Vite + TS strict từ template `vue-ts`, bindings Wails sinh vào `app/ui/wailsjs`. Vì `go:embed` không đọc được thư mục cha, Vite xuất bản build vào `app/core/frontend/dist` (đã ignore). Template còn giữ `HelloWorld.vue` làm giao diện mẫu, thay ở N-07.

(Trước đó dùng tên `app/be`/`app/fe` — đã đổi sang `app/core`/`app/ui` vì app chạy hoàn toàn local trong một tiến trình, không có client-server thật; "core"/"ui" phản ánh đúng vai trò hơn.)

## UI component & styling

- **Không dùng UI library/framework có sẵn** (không Element Plus, Vuetify, Ant Design Vue...) — mọi control tự thiết kế/code từ đầu, mỗi component là `.vue` + `.scss` riêng. Danh mục component dự kiến: xem [[prototype-ui]].
- **SCSS + BEM**, mọi class tiền tố `sora-*` (`.sora-button`, `.sora-button__icon`, `.sora-button--primary`...). Biến dùng chung (màu/spacing/font/z-index) tập trung ở partial (`_variables.scss`, `_mixins.scss`), không viết style trùng lặp.

## Dữ liệu: SQLite

- Một file SQLite duy nhất trên máy người dùng: lịch sử chat, metadata file đã nạp, cache `.md` đã convert, embedding cho RAG...
- Go truy cập DB trực tiếp từ Core; UI không bao giờ chạm DB.
- Migration bằng file `.sql` versioned trong `app/core/database/migrations/` (pattern tham khảo từ dự án `sora-restaurant`), áp dụng tuần tự qua migration runner tự viết.

## Chất lượng code

| | Go (Core) | Vue/TS (UI) |
|---|---|---|
| Type safety | Struct tĩnh, hạn chế `interface{}`/`any` | TypeScript strict mode |
| Lint | `golangci-lint` | ESLint (plugin Vue+TS) + Prettier |
| Unit test | `go test` (package `testing`), coverage cho `internal/` | Vitest + Vue Test Utils |

Kiểm tra bắt buộc trước khi merge: `golangci-lint run`, `go test ./...`, `eslint .` + `vue-tsc --noEmit`, `vitest run` — tất cả phải pass không lỗi. Đây cũng là tiêu chí "xong" dùng trong [[lo-trinh-va-lan]].
