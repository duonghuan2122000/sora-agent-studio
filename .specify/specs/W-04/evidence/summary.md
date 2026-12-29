# Bằng chứng: W-04 — Cập nhật tài liệu sau migrate Wails v3

## T001 — `CLAUDE.md`

Mục "Build/lint/test" đổi `wails build`/`xvfb-run wails dev` → `wails3 build -tags gtk3`/`xvfb-run wails3 dev`, khớp đúng lệnh đã verify thật ở `W-02`. Thêm `-tags gtk3` vào lệnh Go lint/test cho khớp `wiki/pages/wails-v3-migration.md`.

## T002–T004 — `docs/cong-nghe.md`

- Dòng 7, 10, 14: thêm nhãn "(lịch sử — Wails v2)" cho các ghi chú N-01/X-03, thêm đoạn hiện trạng Wails v3 song song (lệnh `wails3 build -tags gtk3`).
- Dòng 18–31 (mục 2 "Kiến trúc tách biệt Core/UI"): đoạn "Hiện trạng áp dụng" đổi từ mô tả v2 (`Bind: []interface{}{app}`, binding tay `wailsjs`) sang v3 (`RegisterService`, binding `wails3 generate bindings`).
- Dòng 125 (bảng tổng hợp công nghệ): "Method binding gốc của Wails v2" → "Wails v3" + `@wailsio/runtime`.

## T005 — `wiki/pages/kien-truc-ky-thuat.md`

- Dòng 18/23/24/25: bỏ khẳng định v2 là hiện trạng ở thân bài chính (mục "Tách biệt Core↔UI"), đổi sang mô tả v3 (`RegisterService`, `Events.On`).
- Dòng 52/54: tách "Hiện trạng sau N-01 (lịch sử — Wails v2)" và thêm đoạn "Hiện trạng sau W-02/W-03 (Wails v3)" mô tả đúng cấu trúc hiện tại (`app/ui/bindings/`, không còn `wailsjs/`).
- Dòng 81: composable import giờ trỏ `app/ui/bindings/.../app.ts`, chú thích lịch sử binding tay trước `W-03`.
- Dòng 143: gắn nhãn "(lịch sử, trước W-03)" cho ghi chú sửa tay `wailsjs`, thêm hướng dẫn mock hiện tại (`@wailsio/runtime`, `app/ui/bindings/...`).
- Mục "Binding `wailsjs` tay vs generate thật" (dòng 171+): đổi tiêu đề gắn nhãn lịch sử, thêm đoạn "Hiện tại (từ W-03)" nói rõ không còn sửa tay.

## T006 — Rà soát `scripts/`

`ls scripts/` chỉ có `.gitkeep` — không có script nào gọi `wails` v2 trực tiếp, không cần sửa.

## T007 — Xác nhận không còn chỗ nói sai hiện trạng

```
$ grep -n "wails v2\|Wails v2" CLAUDE.md docs/cong-nghe.md wiki/pages/kien-truc-ky-thuat.md
```

5 kết quả còn lại, tất cả đều gắn nhãn lịch sử rõ ràng ("lịch sử — Wails v2", "đã bị thay thế bằng Wails v3", "migrate từ Wails v2 sang v3") hoặc đang mô tả sự khác biệt API cũ/mới trong câu — không còn chỗ nào đọc như Wails v2 là quyết định/kiến trúc hiện tại. **SC-001 đạt.**

Mọi lệnh build/dev ghi trong `CLAUDE.md` (`wails3 build -tags gtk3`, `xvfb-run -a wails3 dev`) đối chiếu khớp với kết quả đã verify thật ở `.specify/specs/W-02/evidence/`. **SC-002 đạt** (không chạy lại, chỉ đối chiếu).

Đây là thay đổi tài liệu thuần — không có code/test tự động liên quan để chạy lại.
