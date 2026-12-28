---
title: Lộ trình thi công & các làn
date: 2026-12-28
tags: [lo-trinh, quan-ly-du-an]
sources: [lo-trinh.md]
---

# Lộ trình thi công & các làn

`docs/lo-trinh.md` chia toàn bộ việc thi công thành các **hạng mục ≤4 giờ** (thi công + test đầy đủ cho một phần nghiệp vụ nhỏ), để nhiều người/phiên Claude làm song song mà ít xung đột. Đây là **page đổi thường xuyên nhất** của wiki — chi tiết từng hạng mục (mã, giờ, phụ thuộc, tiêu chí xong) luôn tra trực tiếp `docs/lo-trinh.md`/`raw/lo-trinh.md`, page này chỉ tổng hợp cấu trúc.

## Nguyên tắc chia việc

- Chỉ thi công/test bằng dòng lệnh trên Linux (xem [[moi-truong-thi-cong]]).
- Mỗi hạng mục = một PR nhỏ, hoàn thiện cả thi công lẫn test — không để dang dở.
- **Hợp đồng đi trước**: hạng mục định nghĩa IPC/type mới phải cập nhật file dùng chung ngay trong PR đó (xem [[kien-truc-ky-thuat]]).
- UI dựng trước theo [[prototype-ui]] với dữ liệu mock, nối dữ liệu thật sau, không sửa lại UI đã chốt trừ khi hợp đồng đổi.
- Mỗi làn sở hữu file/thư mục riêng để giảm xung đột khi làm song song (events/types mỗi hạng mục chỉ thêm mới ở cuối file; migration đặt tên theo tiền tố thời gian; mỗi làn component/view/package riêng).
- Chỉ bắt đầu khi phụ thuộc đã `✅` (merge), trừ phụ thuộc ghi `(hđ)` — chỉ cần hợp đồng đã chốt (`🚧` cũng đủ).
- Trạng thái đánh ngay trong ô "Mã": `N-01` chưa làm, `🚧 N-01` đang làm, `✅ N-01` đã xong (slash command `/sora-new-feature` đọc dấu này để tự chọn hạng mục kế tiếp).

## 8 làn

| Làn | Phạm vi | Dựa theo |
| --- | --- | --- |
| `N` — Nền tảng | Scaffold Wails, DB, hợp đồng IPC khung, lint/test tooling, khung layout app | [[kien-truc-ky-thuat]] |
| `C` — Component Library | Toàn bộ UI control `sora-*` dùng chung | [[prototype-ui]] (Components.dc.html) |
| `M` — Hỏi đáp | Màn chat chính: hội thoại, context usage, bước xử lý AI, chỉ số nổi bật, state lỗi/kéo-thả, lưu lịch sử, gọi LLM cơ bản | [[prototype-ui]] (Main.dc.html), [[nghiep-vu-cot-loi]] (3.1) |
| `S` — Cài đặt | Kết nối Model/Provider (CRUD, test kết nối, load model), Prompt & Instruction | [[prototype-ui]] (Settings.dc.html) |
| `F` — Đọc file | Parser PDF/Word/Excel, IPC nạp file | [[nghiep-vu-cot-loi]] (3.2) |
| `D` — Chuyển đổi `.md` | Converter từng định dạng sang Markdown, cache, export | [[nghiep-vu-cot-loi]] (3.3) |
| `A` — Phân tích | Đẩy thẳng context / RAG (chunk, embedding, retrieval), chỉ số nổi bật tự động | [[nghiep-vu-cot-loi]] (3.4) |
| `X` — Hoàn thiện | Nối các state thật (lỗi, context usage), đóng gói/build | Toàn bộ |

Thứ tự phụ thuộc chính: `N` → `C` → khung `M`/`S` → `S` (CRUD kết nối + prompt) → `M` (lưu lịch sử + gọi LLM) → `F` → `D` → `A` → `X`.

## Mốc (milestone)

| Mốc | Hạng mục cần xong | Demo được |
| --- | --- | --- |
| M1 — Khung UI tĩnh | N-01…N-07, C-01…C-08, M-01…M-06, S-01 | Mở app, thấy đủ 3 màn hình đúng prototype, chuyển trạng thái UI bằng dữ liệu mock |
| M2 — Hỏi đáp cơ bản chạy thật | S-02…S-07, M-07, M-08 | Thêm kết nối model thật, hỏi đáp tự do, lịch sử lưu lại |
| M3 — Đọc & chuyển đổi file | F-01…F-06, D-01…D-05 | Nạp file, xem nội dung `.md` đã convert ngay trong chat |
| M4 — Phân tích hoàn chỉnh (MVP) | A-01…A-06, X-01…X-03 | Hỏi đáp dựa trên file lớn (RAG), chỉ số nổi bật tự động, context usage/state lỗi là dữ liệu thật |

Đường găng (một người/một phiên): N-01 → N-02 → N-03/N-04 → N-05 → N-07 → C-01 → C-05 → C-06 → M-01 → S-01 → S-02 → S-03 → M-07 → M-08 → F-01 → D-01 → D-04 → A-01 → A-05.

## Quy trình thi công một hạng mục

Slash command `/sora-new-feature [mã]`: spec → plan → task → implement cho một hạng mục, tự chọn hạng mục kế tiếp nếu không truyền mã (ưu tiên hạng mục chưa đánh dấu có đủ phụ thuộc `✅`), sau đó cập nhật wiki và đánh dấu trạng thái trong `docs/lo-trinh.md`. `/sora-new-features` chạy song song nhiều hạng mục, mỗi hạng mục một worktree + nhánh riêng.

## Trạng thái tiến độ

Tính đến lần ingest gần nhất (2026-12-28): **Đợt 0 (N-01…N-07)**, **làn `C` — Component Library (C-01…C-08)**, **làn `S` — Cài đặt (S-01…S-05, S-07, S-08)** và **làn `F` — Đọc file (F-01…F-07)** đã ✅ toàn bộ (xem [[component-library]], [[man-hinh-hoi-dap-cai-dat]]). Làn `M` — Hỏi đáp: **M-01…M-10 đã ✅ toàn bộ**. Làn `D` — Chuyển đổi `.md`: **D-01…D-05 đã ✅ toàn bộ**. Làn `A` — Phân tích: **A-01…A-07 đã ✅ toàn bộ** (`A-05` ghép RAG+file nhỏ vào `SendMessage` thật, kèm khối "các bước xử lý" hiện đúng tiến trình thật thay vì mock — khép lại làn A, xem [[kien-truc-ky-thuat]]). Làn `X` — Hoàn thiện: **X-01, X-02, X-03, X-04 đã ✅ toàn bộ** (`X-02` nối `SoraChatErrorCard` vào state lỗi thật khi gửi câu hỏi, xem [[kien-truc-ky-thuat]]) — khép lại toàn bộ lộ trình gốc `N`...`X`. Làn `R` — Phản hồi vòng 2 (phát sinh từ phản hồi người dùng khi chạy thử app thật, không có trong lộ trình gốc): **R-01…R-15 đã ✅ toàn bộ** (R-07 sửa vị trí khối "đang xử lý"; R-08 render markdown thật cho câu trả lời AI; R-09 sửa bug Vue reactivity khiến streaming không hiện dần; R-10 khoá `height`+`overflow` để sidebar/khung chat cuộn riêng; R-11 xoá `text-align: center` toàn cục sót lại trong `style.css`; R-12 auto-scroll khung chat khi đang stream; R-13 bỏ lựa chọn "chat tự do" tường minh khỏi dropdown file ngữ cảnh; R-14 chuyển sang dialog chọn file native của Wails, không tái hiện được bug gốc trong cloud nhưng vẫn áp dụng fix theo hướng tiêu chí xong; R-15 gom lịch sử hội thoại lên cùng cấp menu chính `AppShell`) — khép lại toàn bộ làn `R`. Xem [[man-hinh-hoi-dap-cai-dat]], [[kien-truc-ky-thuat]]. Danh sách chi tiết luôn tra ở `docs/lo-trinh.md` mục 11 (Checklist tiến độ thi công) và mục 12 (bảng làn `R`).

> **Lưu ý vận hành (2026-12-28)**: `M-09` và `X-01` chạy song song cùng sửa `App.SendMessage` (`app/core/app.go`) — PR #81 (M-09, chèn `system_prompt`) và PR #82 (X-01, đổi kiểu trả về sang `ChatReply`/đếm token) **xung đột khi merge PR thứ hai**, đã resolve thủ công (giữ cả đoạn chèn `system_prompt` đầu `chatHistory` của M-09 và đoạn đổi kiểu trả về `types.ChatReply`/đếm token của X-01). Lượt chạy song song tiếp theo (`A-06`, `A-07`, `M-10`) **không có xung đột file**: chỉ `M-10` sửa `app.go` (ở vùng `SendMessage`, khác vùng `A-06` thêm `AnalyzeHighlights`), `A-06`/`A-07` không đụng nhau trong `internal/analysis` (A-06 thêm file `highlight.go` riêng, A-07 chỉ sửa `prompt.go`).
