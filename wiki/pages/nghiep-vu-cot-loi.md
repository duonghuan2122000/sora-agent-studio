---
title: Nghiệp vụ cốt lõi
date: 2026-12-27
tags: [nghiep-vu, mvp]
sources: [nghiep-vu.md]
---

# Nghiệp vụ cốt lõi

Sora Agent Studio là app desktop "agent hỗ trợ công việc văn phòng", chạy trên máy cá nhân (Windows/macOS/Linux), giúp xử lý tài liệu và tra cứu thông tin trong một giao diện duy nhất — không cần rời sang trình duyệt hay công cụ khác.

Giai đoạn MVP phục vụ **một người dùng cá nhân trên máy của họ** — chưa có multi-user, phân quyền hay chia sẻ dữ liệu.

## 4 nhóm năng lực cốt lõi

1. **Hỏi đáp thông tin cơ bản** — chat tự do với LLM (API hoặc model local/Ollama), lưu lịch sử trong SQLite, giao diện chat chuẩn (markdown, code block, bảng). Không bao gồm tìm kiếm web real-time ở giai đoạn đầu. `system_prompt` đã lưu (S-06) nay được chèn thật vào mỗi lượt gọi LLM (M-09); context-usage hiển thị (`ContextUsageBadge`, M-02) nay là số token thật thay vì mock, cộng dồn qua các lượt chat (X-01, xem [[kien-truc-ky-thuat]] mục hợp đồng `SendMessage`). Lịch sử hội thoại gửi lên LLM nay bị giới hạn theo ngân sách token (mặc định ~4096, ước lượng ký tự/4) — vượt ngưỡng thì cắt bớt message cũ nhất, luôn giữ system prompt và câu hỏi mới nhất (M-10) — tránh request phình to vô hạn khi hội thoại dài. Khi gửi câu hỏi thất bại (mất mạng hoặc lỗi khác), giao diện nay hiện đúng thẻ lỗi phân loại (`SoraChatErrorCard`: mạng/không xác định) kèm nút "Thử lại" gửi lại đúng câu hỏi vừa thất bại, thay vì dòng chữ lỗi trần (X-02, xem [[kien-truc-ky-thuat]]) — **khép lại hạng mục cuối cùng của toàn bộ `docs/lo-trinh.md`**.
2. **Đọc thông tin từ file PDF/Word/Excel** — parser riêng từng định dạng (PDF: text layer, có thể cần OCR cho bản scan; Word: heading/đoạn/bảng/list; Excel: theo sheet, giữ cấu trúc hàng/cột), nạp file qua kéo-thả hoặc chọn file, xử lý file lớn theo trang/chunk để không treo UI. Parser Excel (`ParseExcel`, F-01), Word (`ParseDocx`, F-02) và PDF text layer (`ParsePDF`, F-03) đã có ở `internal/parser/` — xem [[kien-truc-ky-thuat]] cho chi tiết thư viện dùng và giới hạn.
3. **Chuyển đổi sang `.md`** — mục đích kép: (a) xuất cho người dùng (dễ đọc/lưu/đưa vào hệ thống khác), (b) làm **lớp chuẩn hoá duy nhất** để AI xử lý đồng nhất mọi loại file gốc. Có cache kết quả convert, cho export ra ngoài.
4. **Phân tích thông tin** — biến tài liệu tĩnh thành insight: tóm tắt, trích xuất số liệu, trả lời câu hỏi theo nội dung file, phát hiện xu hướng dữ liệu Excel. File nhỏ: đẩy thẳng `.md` vào context; file lớn: RAG (chunk + embedding + retrieval). **Hoàn chỉnh toàn bộ** (A-01…A-07, xem [[kien-truc-ky-thuat]]): hỏi đáp theo file đã nạp nay dùng đúng ngữ cảnh file (nhỏ: đẩy thẳng; lớn: top-k chunk liên quan nhất, không re-embed lại mỗi câu hỏi) thay vì chat chung chung, khối "các bước AI đang xử lý" hiện đúng tiến trình thật thay vì mock cố định (A-05). Nội dung file/chunk chèn vào prompt được bọc trong khối delimiter chống prompt injection, kèm tên nguồn để model trích dẫn (A-07). Chỉ số nổi bật tự động cho file Excel (panel M-04/A-06) từng là một phần của nhóm "Phân tích thông tin" nhưng **đã bị gỡ bỏ hoàn toàn ở `RM-01`** — không còn thuộc phạm vi sản phẩm, xem [[man-hinh-hoi-dap-cai-dat]] mục `RM-01`.

Chi tiết kiến trúc/kỹ thuật cho từng nhóm xem [[kien-truc-ky-thuat]]; cách các nhóm này được chia thành hạng mục thi công xem [[lo-trinh-va-lan]].

## Luồng nghiệp vụ tổng thể

```
Người dùng mở app
   ├─ (A) Hỏi đáp tự do ──► Chat trực tiếp với LLM
   └─ (B) Nạp file (PDF/Word/Excel)
         → Parser đọc raw content theo định dạng
         → Converter chuẩn hoá → Markdown (cache)
             ├─► Xem/tải file .md đã convert
             └─► Đặt câu hỏi về tài liệu
                   → File nhỏ: đẩy thẳng .md vào prompt
                   → File lớn: chunk + embedding + retrieval (RAG)
                   → LLM trả lời: tóm tắt / trích xuất / phân tích xu hướng
```

UI hợp nhất cả 4 nhóm năng lực vào **một màn hình chat duy nhất** (không tách tab riêng cho đọc file/phân tích) — xem [[prototype-ui]] mục "Hỏi đáp".

## Ràng buộc & ngoài phạm vi

- **Privacy-first**: dữ liệu tài liệu có thể nhạy cảm → ưu tiên xử lý/lưu local, hạn chế gửi toàn bộ nội dung file ra LLM API bên thứ ba trừ khi người dùng chấp nhận.
- Xử lý file lớn phải bất đồng bộ, hiển thị tiến trình — không làm gián đoạn trải nghiệm.
- Markdown sinh ra phải giữ đúng cấu trúc bảng/số liệu gốc (đặc biệt Excel) — sai ở bước convert kéo theo sai ở bước phân tích.
- **Ngoài phạm vi giai đoạn đầu**: chỉnh sửa trực tiếp nội dung PDF/Word/Excel gốc (chỉ đọc + chuyển đổi, không phải trình soạn thảo); tự động hoá workflow văn phòng phức tạp (ký số, phê duyệt...); nhiều người dùng cùng truy cập một phiên (collaborative editing).

## Rủi ro cần lưu ý

- PDF dạng ảnh/scan không có text layer → cần OCR riêng. Parser PDF hiện tại (F-03) chỉ đọc text layer, trang scan trả về text rỗng (không coi là lỗi). **Kết luận spike OCR (F-04, xem `docs/nghiep-vu.md` mục 3.2 cho chi tiết đầy đủ)**: khả thi, dùng `tesseract-ocr` qua CLI (gọi từ Go bằng `os/exec`, tránh CGO) — nhận dạng đúng 100% trên ảnh text sạch có dấu tiếng Việt, < 1 giây/trang; chưa thử trên ảnh scan thật (nhiễu/nghiêng/mờ) nên cần kiểm thử lại khi thi công thật. Rủi ro còn lại: đóng gói binary `tesseract` cho Windows/macOS (liên quan `X-03`).
