# Spec — M-02

**Mã PBI**: M-02
**Hạng mục lộ trình**: M-02

Hạng mục lộ trình M-02: Context-usage indicator (icon + progress bar nhỏ + "x/y token") trong header, nhận props từ ngoài (chưa nối BE thật)

- Phạm vi: FE
- Giờ: 1
- Phụ thuộc: M-01, C-07 (cả hai đã ✅)
- Tiêu chí xong: Component riêng `ContextUsageBadge.vue` nhận `used`/`total`; test tính % hiển thị đúng

Ghi chú: phạm vi chỉ gồm đúng hạng mục này, chưa nối BE (dữ liệu mock/props tĩnh truyền từ ngoài, BE thật nối ở X-01).

## Yêu cầu

- Component `ContextUsageBadge.vue` nhận props `used: number`, `total: number`.
- Hiển thị: icon nhỏ, `sora-progress` (percent = round(used/total*100), tối đa 100, tối thiểu 0), nhãn "x/y token".
- Đặt trong header của `HoiDapView.vue` (bên cạnh model select), dùng dữ liệu mock cứng tại chỗ gọi.
- Test: tính % hiển thị đúng với vài cặp used/total (kể cả total=0 tránh chia 0).
