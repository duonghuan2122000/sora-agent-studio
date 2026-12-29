# Test case — V-07: Resize width panel xem file

## T002 — `HoiDapView.spec.ts`

- `kéo handle resize panel bên phải → width đổi đúng theo chiều kéo, giữ qua lần mở panel khác trong phiên (V-07)`: mở panel ("Chỉ số nổi bật"), kéo handle sang trái 100px → width `300px → 400px`; đóng rồi mở lại panel → vẫn giữ `400px` (FR-003). PASS
- `kéo handle vượt quá giới hạn → width dừng lại đúng min/max, không vượt (V-07)`: kéo mạnh sang trái → chặn đúng `640px` (max); kéo mạnh sang phải → chặn đúng `240px` (min) (FR-002/SC-002). PASS
- Toàn bộ 40 test trong file đều PASS — không hồi quy các test khác.

## T003 — Build & test tổng hợp

```
# npx vue-tsc --noEmit (app/ui) — pass
# npx vitest run (app/ui) — 29 file, 156 test, tất cả PASS
```

Ghi chú: Không đổi BE, không persist width qua lần mở app (đúng phạm vi/giả định trong spec).
