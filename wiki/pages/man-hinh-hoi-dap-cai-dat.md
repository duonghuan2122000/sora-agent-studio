---
title: Màn Hỏi đáp & Cài đặt (làn M/S)
date: 2026-12-27
tags: [view, lan-m, lan-s]
sources: [lo-trinh.md, prototype/Main.dc.html, prototype/Settings.dc.html]
---

# Màn Hỏi đáp & Cài đặt (làn `M`/`S`)

Hai view chính của app, mỗi làn sở hữu file view riêng trong `app/ui/src/views/`, chỉ dùng lại component `sora-*` đã có ở [[component-library]] — xem nguyên tắc chia việc ở [[lo-trinh-va-lan]].

## Đã hoàn thành

- **M-01 — khung view Hỏi đáp** (`app/ui/src/views/HoiDapView.vue`): sidebar (nút phiên mới, "File trong phiên này", lịch sử hội thoại, user), header (tiêu đề + `sora-select` chọn model), khung chat (`sora-chat-bubble`) + input bar (`sora-textarea` + 2 `sora-button` icon-only). Toàn bộ dữ liệu mock cứng. Quyết định: sidebar của view **không lặp lại** nav Hỏi đáp/Cài đặt vì `AppShell.vue` (N-07) đã có sidebar+nav riêng bọc ngoài mọi view — chỉ giữ phần đặc thù phiên hỏi đáp.
- **S-01 — khung view Cài đặt** (`app/ui/src/views/CaiDatView.vue`): 2 tab "Model & Provider" / "Prompt & Instruction" bằng `sora-tabs`. Tab Model: danh sách kết nối mock (`sora-button` sửa/đặt mặc định/xoá) + form thêm kết nối (`sora-input` + `sora-select`). Tab Prompt: 2 `sora-textarea` (system/user prompt) + nút khôi phục/lưu. Toàn bộ mock, chưa nối IPC. Quyết định: chưa thêm bảng "Model khả dụng" (thuộc S-05) để tránh trùng lặp khi nối thật.
- **S-02 — BE model_connections** (`app/core/internal/connections/`, migration `0002_model_connections.sql`): bảng `model_connections` + unique partial index đảm bảo chỉ 1 kết nối mặc định (tầng DB) cộng logic transaction (tầng repository). IPC `ListConnections`/`SaveConnection`/`DeleteConnection`/`SetDefaultConnection` bind trực tiếp trên `App` (theo pattern `Greet` có sẵn, không có lớp service riêng trong `pkg/`). Type `ModelConnection` thêm cuối `types.go`/`types.ts`. Quyết định bảo mật: `api_key` lưu **plaintext** trong SQLite local (kèm TODO mã hoá tại rest sau) — vì DB hoàn toàn local, chưa có đồng bộ/export, đây mới là khung CRUD.

## Còn lại

- Làn `M`: M-02 (context-usage badge), M-03 (các bước AI đang xử lý), M-04 (panel chỉ số nổi bật), M-05 (state lỗi), M-06 (overlay kéo-thả), M-07 (lưu lịch sử BE), M-08 (nối LLM thật).
- Làn `S`: S-03 (nối IPC S-02 vào UI S-01), S-04 (kiểm tra kết nối), S-05 (tải danh sách model), S-06 (BE app_settings), S-07 (nối tab Prompt).
