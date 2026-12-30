---
title: Lộ trình thi công & các làn
date: 2026-12-30
tags: [lo-trinh, quan-ly-du-an]
sources: [lo-trinh.md, lo-trinh-v2.md]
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

## Lộ trình v2 (`docs/lo-trinh-v2.md`) — bổ sung, không sửa `lo-trinh.md`

`lo-trinh-v2.md` thêm các làn mới, độc lập về mã với v1, mỗi làn phụ thuộc một số hạng mục `✅` của v1 (chi tiết tra `raw/lo-trinh-v2.md` mục "Phụ thuộc vào lộ trình v1" của từng làn):

| Làn | Phạm vi | Trạng thái (2026-12-30) |
| --- | --- | --- |
| `P` — Plugin (Connectors & Skills) | Tool-calling core, CRUD/thực thi Connector, lưu trữ/nạp Skill, màn Plugin | Chưa làm (P-01…P-10) |
| `W` — Nâng cấp Wails v2→v3 | Tiền đề để dùng package updater chính thức ở làn `U` | ✅ toàn bộ (W-01…W-04) |
| `U` — Update App | CD build/publish GitHub Actions, kiểm tra + thông báo bản mới (ký Ed25519) | ✅ toàn bộ (U-01…U-07) |
| `V` — Preview Markdown trong chat | Render `.md` thật (marked+dompurify), file chip gọn + panel xem nội dung, chỉ báo file tường minh từ LLM | ✅ toàn bộ (V-01…V-07) |
| `H` — Fix tiêu đề hội thoại | Cắt tiêu đề theo rune (không vỡ ký tự có dấu), tiêu đề khung chat theo đúng hội thoại | ✅ toàn bộ (H-01, H-02) |
| `G` — Fix lệch giao diện (regression sau `R-15`) | Gộp cột "File trong phiên này" vào sidebar chung, ẩn "Lịch sử hội thoại" ở màn khác Hỏi đáp, soát lại layout Cài đặt | ✅ toàn bộ (G-01, G-02, G-03) |
| `T` — Thu gọn Tray & Thông báo | Thu nhỏ xuống system tray, OS notification khi có trả lời, focus đúng phiên khi click | ✅ toàn bộ (`T-01`→`T-07`; `T-05` chưa nối click thật trên OS — xem ghi chú) |
| `K` — Crawl URL trong Hỏi đáp | Tự tải nội dung trang web khi câu hỏi có URL, chống SSRF, cache, hiện preview | ✅ toàn bộ (K-01…K-06) |
| `V2` — Content message có cấu trúc | Đổi `content` sang mảng `MessageBlock` (JSON) thay marker-in-text, fallback khi LLM trả sai định dạng | ✅ toàn bộ (V2-01…V2-03) |
| `L` — Log request/response LLM | Ghi log mỗi lần gọi `llm.Chat`/`ChatStream` ra file, phục vụ debug | ✅ toàn bộ (L-01) |
| `PG` — Phân trang tin nhắn | `GetConversation` tải 20 message gần nhất + `HasMore`, tải thêm khi cuộn lên đầu | ✅ toàn bộ (PG-01, PG-02) |
| `RM` — Bỏ tính năng Chỉ số nổi bật | Gỡ `AnalyzeHighlights`/`HighlightResult`/`useHighlights`, giữ nguyên panel xem file | ✅ toàn bộ (RM-01) |

### `G-01` — Gộp cột "File trong phiên này" vào sidebar chung

Trước đây `HoiDapView.vue` giữ riêng `<aside class="sora-hoi-dap__sidebar">` làm cột thứ 3 (lệch so với prototype chỉ có 2 cột: sidebar chung + khung chat) — hệ quả của `R-15` khi "Lịch sử hội thoại" được gom lên `AppShell` nhưng khối file vẫn ở lại `HoiDapView`. `G-01` chuyển khối này sang `AppShell.vue` (dưới "Lịch sử hội thoại"), chỉ hiện khi route là `/hoi-dap`:

- `AppShell.vue` gọi thêm 1 instance `useSessionFiles()` độc lập (composable không phải singleton — mỗi lần gọi tạo `ref`+listener riêng) chỉ để hiển thị; `HoiDapView.vue` vẫn giữ instance riêng của nó cho logic chat (`useChat`, `excelFile`, `doneFiles`) — chấp nhận 2 cặp listener cùng nghe 1 event global thay vì refactor sang chia sẻ state qua provide/inject (tránh đổi kiến trúc chỉ để hiển thị 1 danh sách).
- Khối file dùng lại nguyên `sora-file-chip`, pattern `&__section-label` đã có ở `AppShell`.
- Spec/plan/test case: `.specify/specs/G-01/`.

Xem [[kien-truc-ky-thuat]] (composable `useSessionFiles`, `AppShell`/`HoiDapView`), [[man-hinh-hoi-dap-cai-dat]] (bố cục màn Hỏi đáp).

### `G-02` — Ẩn "Lịch sử hội thoại" ở các màn khác Hỏi đáp

`R-15` gom "Lịch sử hội thoại" lên `AppShell.vue` nhưng hiện xuyên suốt mọi màn (kể cả Cài đặt) — không đúng ý đồ ban đầu, chỉ nên hiện ở Hỏi đáp. `G-02` bọc khối này trong `<template v-if="isHoiDap">`, tái dùng đúng computed `isHoiDap` đã thêm ở `G-01` cho khối "File trong phiên này" (route hiện tại là `/hoi-dap`) — không tạo computed mới, dùng `v-if` (ẩn hẳn khỏi DOM) chứ không `v-show`/CSS. Dữ liệu `historyItems`/`activeConversationId` (qua `useConversationHistory`) vẫn tải/giữ nguyên như cũ, chỉ ẩn phần render. **Thay đổi hành vi có chủ đích**: 2 bài test cũ của `R-15` khẳng định "Lịch sử hội thoại" hiện cả ở Cài đặt và có thể bấm mở hội thoại từ đó — nay viết lại theo hành vi mới (ẩn ở Cài đặt; bấm mở hội thoại chỉ còn thao tác được khi đang ở Hỏi đáp). Spec/plan/test case: `.specify/specs/G-02/`.

### `G-03` — Soát lại layout CaiDatView khớp Settings.dc.html

Soát `CaiDatView.vue` so với `prototype/Settings.dc.html` sau khi `G-01`/`G-02` đổi sidebar chung: bố cục 1 cột, `max-width: 900px`, padding `36px 44px`, khối "Kết nối đã lưu" dạng card viền nhấn cho kết nối mặc định — tất cả **đã đúng từ trước**, không cần sửa. Lỗi thực tế phát hiện khi soát: `.sora-view--cai-dat` không có `min-height: 0`/`overflow-y: auto`, trong khi khung cha `.sora-app-shell__content` (`AppShell.vue`) đã khoá `overflow: hidden` (theo quy ước R-10) — trên màn hình thấp, nội dung form dài hơn vùng hiển thị bị **cắt mất hoàn toàn, không cuộn được** (xác nhận bằng `agent-browser eval` đo `scrollHeight`/`clientHeight` thật, không chỉ nhìn ảnh tĩnh). Sửa bằng cách thêm `min-height: 0; overflow-y: auto;` vào `.sora-view--cai-dat`, đúng pattern R-10 đã áp dụng ở `HoiDapView`/`AppShell`. Test CSS mới: `CaiDatView.layout.spec.ts` (cùng kiểu với `HoiDapView.layout.spec.ts`). Spec/plan/test case: `.specify/specs/G-03/`.

**Làn `G` hoàn tất toàn bộ (G-01, G-02, G-03)** sau mục này.

### `PG-01` — BE phân trang GetConversation

Đổi hẳn `Repository.GetConversation` (`app/core/internal/history/history.go`) sang nhận `beforeMessageID int64, limit int` thay vì chỉ `id int64`: `limit <= 0` → không giới hạn (lấy hết, thứ tự tăng dần ASC — giữ nguyên hành vi cũ); `limit > 0` → lấy `limit+1` dòng mới nhất (DESC, có điều kiện `id < beforeMessageID` nếu đã truyền), tính `HasMore` (còn dư 1 dòng), cắt về đúng `limit`, đảo lại thành thứ tự tăng dần. Thêm field `HasMore bool` vào `types.ConversationDetail` (mirror `app/ui/src/shared/types.ts`).

**Quyết định kỹ thuật quan trọng — tách 2 tầng để tránh hồi quy ngữ cảnh gửi model**: `App.GetConversation` (tầng IPC công khai, `app/core/app.go`) luôn ép `limit = 20` khi FE gọi với `limit <= 0` — khớp tiêu chí "API công khai mặc định trả 20 message gần nhất". Nhưng call site **nội bộ** trong luồng `SendMessage` (build ngữ cảnh lịch sử gửi cho model trả lời) gọi thẳng `a.history.GetConversation(id, 0, 0)` — `limit=0` ở tầng repository nghĩa là "không giới hạn" — nên model vẫn nhận toàn bộ lịch sử hội thoại như trước `PG-01`, không bị cắt còn 20 tin nhắn gần nhất (tránh hồi quy chất lượng trả lời khi hội thoại dài). Đây là lý do `limit` có 2 tầng ý nghĩa khác nhau (repository: "0 = không giới hạn"; App/IPC: "0 = mặc định 20") — cố ý, ghi rõ trong code comment và `plan.md`.

FE (`app/ui/src/composables/useChat.ts`, `loadConversation`) đổi lời gọi thành `GetConversation(id, 0, 0)` — chỉ để khớp chữ ký IPC mới, chưa có UX tải thêm khi cuộn (đó là `PG-02`). Bindings Wails phải regenerate lại (`wails3 generate bindings`) vì đổi chữ ký `App.GetConversation`. Spec/plan/test case: `.specify/specs/PG-01/`.

### `PG-02` — FE loading + tự động tải thêm khi cuộn lên đầu khung chat

Hoàn thiện UX phân trang ở `useChat.ts`/`HoiDapView.vue`, dùng `HasMore` từ `PG-01`:

- `useChat.ts` thêm `hasMore`, `loadingConversation` (đang mở hội thoại), `loadingMore` (đang tải thêm tin cũ), và `loadMoreHistory()` — gọi `GetConversation(conversationId, beforeMessageID, 20)` với `beforeMessageID = messages.value[0].id` (tin nhắn cũ nhất đang có), nối kết quả vào **đầu** `messages.value`. Tự chặn gọi chồng (return sớm nếu `loadingMore`/`!hasMore`/chưa có tin nhắn nào).
- `HoiDapView.vue`: `v-if="loadingConversation"` hiện `SoraSpinner` thay cả khung chat (component có sẵn từ Component Library, lần đầu được dùng thật trong code); `v-if="loadingMore"` hiện spinner nhỏ ở đầu danh sách (không thay cả khung).
- **Giữ vị trí cuộn khi tải thêm (kỹ thuật chuẩn cho "infinite scroll lên trên")**: `@scroll` trên `chatRef`, khi `scrollTop <= 40px` và còn `hasMore` → lưu `scrollTopBefore`/`scrollHeightBefore`, gọi `loadMoreHistory()`, `await nextTick()`, rồi `scrollTop = scrollTopBefore + (scrollHeightAfter - scrollHeightBefore)` — bù đúng phần chiều cao vừa chèn thêm ở trên để điểm đang xem không nhảy.
- **Không xung đột với watch tự-cuộn-xuống-đáy của R-12**: watch đó kiểm `isNearBottom(el)` (đọc `scrollTop` hiện tại) trước khi quyết định cuộn xuống — khi người dùng đang ở đầu khung chat (not near bottom) để trigger tải thêm, điều kiện này tự nhiên là `false` nên R-12 không chạy nhầm; không cần thêm cờ loại trừ nào khác.
- Test (`useChat.spec.ts`, `HoiDapView.spec.ts`) xác nhận bằng promise trì hoãn (giữ `GetConversation` chưa resolve) để quan sát đúng trạng thái loading trung gian — jsdom không tính layout thật (`scrollHeight`/`clientHeight` luôn 0), nên không kiểm tra giữ-vị-trí-cuộn bằng pixel thật được; xác nhận qua test gọi đúng API + hiển thị đúng state, phần hành vi cuộn thật để lại cho đối chiếu bằng mắt khi có BE thật.
- Spec/plan/test case: `.specify/specs/PG-02/`.

**Làn `PG` hoàn tất toàn bộ (PG-01, PG-02)** sau mục này.

### `RM-01` — Gỡ bỏ toàn bộ tính năng "Chỉ số nổi bật"

Khép làn `RM` (1 hạng mục). Gỡ sạch tính năng từng thêm ở `M-04`/`A-06`: BE xóa `AnalyzeHighlights` (`app.go`), `internal/analysis/highlight.go`, type `HighlightCard`/`HighlightResult`; FE xóa `useHighlights.ts`, `useInsightPanel.ts`, mirror type trong `shared/types.ts`; `HoiDapView.vue` thu hẹp panel bên phải (`aside.sora-hoi-dap__insight`, V-05/V-07) còn đúng 1 chế độ (xem file), bỏ hẳn nhánh hiển thị highlight cards và các nút liên quan. Chi tiết: [[man-hinh-hoi-dap-cai-dat]] mục `RM-01`. Spec/plan/test case: `.specify/specs/RM-01/`.
