---
title: Prototype UI
date: 2026-12-27
tags: [ui, prototype, artifact]
sources: [lo-trinh.md]
---

# Prototype UI

Thiết kế bằng Claude Artifacts (Design canvas): https://claude.ai/artifact/PG89A5EsTbRb3mcDKjLdyK. Bản xuất tĩnh `.dc.html` lưu trong `prototype/` của repo (`prototype/README.md` có hướng dẫn). 3 artboard:

## Components.dc.html — Component Library

Danh mục UI control `sora-*` dùng chung (xem [[kien-truc-ky-thuat]] về quy ước tự build/BEM): `sora-button`, `sora-input`/`sora-textarea`/`sora-select`, `sora-tag`, `sora-file-chip`/`sora-dropzone`, `sora-tabs`/`sora-nav-item`, `sora-chat-bubble`, `sora-progress`/`sora-spinner`/`sora-avatar`, `sora-modal`. Mỗi nhóm tương ứng một hạng mục làn `C` trong [[lo-trinh-va-lan]].

## Main.dc.html — "Hỏi đáp" (màn hình chính)

Hợp nhất cả 4 nhóm năng lực nghiệp vụ ([[nghiep-vu-cot-loi]]) vào một luồng chat duy nhất — **không** tách tab "Hội thoại"/"Nội dung .md"/"File gốc" riêng; nội dung file/markdown hiện ngay trong câu trả lời của AI khi người dùng hỏi.

Các state đã thiết kế:
- Sidebar: nút phiên mới, nav (Hỏi đáp/Cài đặt, không gạch chân), "File trong phiên này" (không có ô input kéo-thả tĩnh — kéo file vào thẳng khung chat), lịch sử hội thoại.
- Header: tiêu đề, chọn model, context-usage indicator, toggle panel "Chỉ số nổi bật" (**mặc định ẩn**, chỉ hiện khi người dùng bấm).
- Khối "các bước AI đang xử lý" — mở/thu gọn, mỗi bước có trạng thái `done`/`doing` (spinner xoay)/`pending` (vòng tròn chấm, không làm giảm tương phản chữ).
- 2 state lỗi: lỗi mạng, lỗi không xác định — card đỏ nhạt kèm nút "Thử lại" (lỗi không xác định có thêm "Xem chi tiết lỗi").
- Overlay kéo-thả: phủ khung chat khi người dùng kéo file vào, hiển thị "Kéo-thả hoặc đính kèm file" (viền nét đứt).

## Settings.dc.html — "Cài đặt"

2 tab:
- **Model & Provider**: danh sách kết nối (chuẩn OpenAI-compatible: Base URL + API Key + Model ID + header xác thực), form thêm kết nối, nút "Kiểm tra kết nối", nút "Tải danh sách model từ Base URL này" (đổ vào bảng model editable).
- **Prompt & Instruction**: textarea "System prompt" (có nút "Khôi phục mặc định"), textarea "User prompt mặc định", nút "Lưu thay đổi".

Các hạng mục làn `M`/`S` trong [[lo-trinh-va-lan]] dựng UI theo đúng 2 artboard này trước (dữ liệu mock), rồi nối dữ liệu/IPC thật sau — không sửa lại UI đã chốt trừ khi hợp đồng đổi.
