# Nghiệp vụ dự án: Sora Agent Studio

## 1. Bối cảnh

Nhu cầu: một ứng dụng desktop đóng vai trò trợ lý AI cho công việc văn phòng, chạy trên máy cá nhân (Windows/macOS/Linux), giúp người dùng xử lý tài liệu và tra cứu thông tin nhanh hơn mà không cần rời khỏi một giao diện duy nhất.

## 2. Mục tiêu tổng quát

Xây dựng app desktop "agent hỗ trợ công việc văn phòng" với 4 nhóm năng lực cốt lõi:

1. Hỏi đáp thông tin cơ bản
2. Đọc thông tin từ file PDF, Word, Excel...
3. Chuyển đổi các file PDF, Word, Excel thành file `.md`
4. Phân tích thông tin

## 3. Phân tích từng mục tiêu

### 3.1. Hỏi đáp thông tin cơ bản

- **Mục đích:** cho phép người dùng trò chuyện tự do với AI để hỏi kiến thức chung, giải thích khái niệm, soạn thảo nhanh (email, ghi chú...) mà không cần mở trình duyệt hay công cụ khác.
- **Yêu cầu kỹ thuật:**
  - Tích hợp LLM API (Claude, OpenAI...) hoặc model local (Ollama) để phục vụ offline/không phụ thuộc mạng.
  - Lưu lịch sử hội thoại (SQLite local) để người dùng xem lại, tiếp tục phiên cũ.
  - Giao diện chat quen thuộc: khung nhập, hiển thị markdown, code block, bảng.
- **Phạm vi không bao gồm:** tìm kiếm web real-time (có thể là tính năng mở rộng sau).

### 3.2. Đọc thông tin từ file PDF/Word/Excel

- **Mục đích:** cho phép AI "nhìn thấy" nội dung tài liệu văn phòng phổ biến, làm nền tảng để trả lời câu hỏi và phân tích dựa trên tài liệu thật, thay vì chỉ dựa vào kiến thức chung của model.
- **Yêu cầu kỹ thuật:**
  - Parser riêng cho từng định dạng:
    - PDF: trích xuất text, có thể cần OCR cho PDF dạng ảnh/scan.
    - Word (.docx): trích xuất heading, đoạn văn, bảng, danh sách.
    - Excel (.xlsx/.csv): trích xuất theo sheet, giữ cấu trúc hàng/cột.
  - Giao diện kéo-thả (drag & drop) hoặc chọn file để nạp tài liệu vào phiên làm việc.
  - Xử lý file lớn: đọc theo trang/chunk, tránh treo UI.
- **Rủi ro cần lưu ý:** file PDF scan không có text layer (ảnh thuần) cần OCR riêng, độ chính xác không tuyệt đối.
  - **Kết luận spike OCR (F-04):** khả thi. Engine `tesseract-ocr` (CLI, gói Ubuntu/Debian `tesseract-ocr` + data ngôn ngữ `tesseract-ocr-vie`) chạy tốt trên môi trường Linux cloud, không cần CGO/build phức tạp — Go core có thể gọi qua `os/exec` (`tesseract <ảnh> - -l vie+eng`) hoặc binding Go (ví dụ `gosseract`, cũng cần `libtesseract` cài sẵn qua CGO). Quy trình: convert PDF ảnh → PNG (dùng `poppler-utils`/`pdftoppm`, khuyến nghị 300 DPI) → tesseract OCR ảnh đó.
  - **Chi phí:** `tesseract-ocr` + `tesseract-ocr-vie` + `poppler-utils` ~9MB tải về qua `apt`, không cần mạng ngoài lúc chạy (model ngôn ngữ cài sẵn offline), license mở (Apache 2.0), tốc độ OCR 1 trang < 1 giây trên máy cloud thường.
  - **Độ chính xác:** thử trên 1 ảnh mẫu text rõ, font chuẩn, có dấu tiếng Việt (hoá đơn giả lập) — nhận dạng đúng 100% ký tự kể cả dấu thanh/dấu mũ tiếng Việt. Lưu ý: mẫu thử là ảnh text sạch (không nhiễu/nghiêng/mờ như ảnh scan thật); cần thử thêm với ảnh scan thật (có nhiễu, nghiêng, độ phân giải thấp) trước khi đưa vào production để đánh giá lại độ chính xác thực tế.
  - **Đề xuất:** dùng `tesseract` qua CLI (`os/exec`) thay vì binding CGO để tránh phụ thuộc build phức tạp khi đóng gói Wails đa nền tảng; cần đóng gói/cài kèm binary `tesseract` + traineddata ngôn ngữ cho từng OS khi thi công thật (Windows/macOS cần tải bản cài riêng, không có sẵn như Linux apt).

### 3.3. Chuyển đổi file PDF/Word/Excel sang `.md`

- **Mục đích kép:**
  1. **Xuất cho người dùng:** chuẩn hoá tài liệu thành Markdown dễ đọc, dễ lưu trữ, dễ đưa vào hệ thống khác (wiki, git, ghi chú).
  2. **Định dạng trung gian nội bộ cho AI:** vì bản chất của mục tiêu "phân tích thông tin" phụ thuộc vào việc có text, nên `.md` đóng vai trò là **lớp chuẩn hoá duy nhất** để AI xử lý đồng nhất mọi loại file đầu vào — không cần biết file gốc là PDF hay Excel, AI chỉ làm việc trên Markdown.
- **Yêu cầu kỹ thuật:**
  - Quy tắc mapping cấu trúc gốc → Markdown:
    - Heading Word → heading Markdown (`#`, `##`...).
    - Bảng Excel/Word → bảng Markdown (`| cột |`).
    - Danh sách → list Markdown (`-`, `1.`).
  - Cache kết quả convert để không phải xử lý lại khi mở lại file.
  - Cho phép export file `.md` ra ngoài (lưu/tải xuống).

### 3.4. Phân tích thông tin

- **Mục đích:** biến tài liệu tĩnh thành insight hữu ích — tóm tắt, trích xuất số liệu, trả lời câu hỏi cụ thể dựa trên nội dung file, phát hiện xu hướng trong dữ liệu Excel.
- **Yêu cầu kỹ thuật:**
  - Với file nhỏ: đẩy toàn bộ nội dung `.md` vào context của LLM để hỏi đáp trực tiếp.
  - Với file lớn (vượt context window): cần RAG — chunk nội dung, tạo embedding, lưu vector store local (SQLite + vector extension, hoặc Chroma/LanceDB), truy xuất đoạn liên quan khi có câu hỏi.
  - Với Excel: có thể cần xử lý riêng (tính toán, biểu đồ, phát hiện xu hướng) ngoài khả năng suy luận ngôn ngữ thuần của LLM.
- **Phụ thuộc:** chức năng này chỉ hoạt động tốt khi 3.2 và 3.3 đã hoàn chỉnh — "phân tích" là lớp nghiệp vụ trên cùng, dùng dữ liệu đã được đọc và chuẩn hoá.

## 4. Luồng nghiệp vụ tổng thể

```
Người dùng mở app
   │
   ├─ (A) Hỏi đáp tự do ──────────────► Chat trực tiếp với LLM
   │
   └─ (B) Nạp file (PDF/Word/Excel)
         │
         ▼
     Parser đọc raw content theo từng định dạng
         │
         ▼
     Converter chuẩn hoá → Markdown (lưu cache nội bộ)
         │
         ├─► Người dùng xem/tải file .md đã convert
         │
         └─► Người dùng đặt câu hỏi về tài liệu
                │
                ▼
         File nhỏ: đẩy thẳng .md vào prompt
         File lớn: chunk + embedding + retrieval (RAG)
                │
                ▼
         LLM trả lời: tóm tắt / trích xuất / phân tích xu hướng
```

## 5. Các vai trò liên quan (giai đoạn đầu)

Ở giai đoạn MVP, app phục vụ **một người dùng cá nhân trên máy của họ** — chưa có khái niệm multi-user, phân quyền hay chia sẻ dữ liệu giữa nhiều người. Các vai trò mở rộng (nếu có nhóm/tổ chức dùng chung) sẽ được định nghĩa khi dự án phát triển đến giai đoạn đa người dùng.

## 6. Ràng buộc & lưu ý nghiệp vụ

- Dữ liệu tài liệu của người dùng là nhạy cảm (có thể chứa thông tin công việc nội bộ) → ưu tiên xử lý và lưu trữ **local trước**, hạn chế gửi toàn bộ nội dung file ra ngoài nếu dùng LLM API bên thứ ba, trừ khi người dùng chấp nhận.
- Tốc độ phản hồi khi đọc/convert file lớn phải đủ nhanh để không làm gián đoạn trải nghiệm — xử lý bất đồng bộ, hiển thị tiến trình.
- Markdown sinh ra phải **giữ đúng cấu trúc bảng/số liệu** của file gốc (đặc biệt với Excel), vì sai lệch ở bước convert sẽ kéo theo sai lệch ở bước phân tích.

## 7. Ngoài phạm vi (giai đoạn đầu)

- Chỉnh sửa trực tiếp nội dung PDF/Word/Excel gốc (app chỉ đọc và chuyển đổi, không phải trình soạn thảo).
- Tự động hoá quy trình văn phòng phức tạp (ký số, workflow phê duyệt...).
- Nhiều người dùng cùng truy cập một phiên làm việc (collaborative editing).
