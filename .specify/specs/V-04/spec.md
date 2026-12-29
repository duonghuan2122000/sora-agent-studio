# Đặc tả tính năng: Nút tải file .md cho mọi khối markdown

**Mã PBI**: V-04
**Hạng mục lộ trình**: V-04
**Ngày tạo**: 2026-12-29
**Trạng thái**: Nháp

## Mô tả tổng quan

Khi trợ lý trả lời một câu hỏi bằng nội dung Markdown (ví dụ người dùng yêu cầu "tạo file .md tổng hợp..."), khối trả lời hiện render preview đúng định dạng nhưng không có cách nào để tải nội dung đó về máy dưới dạng file `.md`. Nút "Tải file .md" hiện chỉ xuất hiện khi khối markdown đến từ luồng convert file đã upload (D-05). Tính năng này bổ sung nút tải cho mọi khối markdown trong câu trả lời, bất kể nguồn gốc.

## Kịch bản & luồng người dùng

### Luồng chính

Người dùng gõ câu hỏi yêu cầu AI tạo nội dung dạng markdown (không đính kèm file nào) → AI trả lời bằng nội dung có cú pháp markdown (heading, bảng, danh sách, in đậm...) → khối trả lời hiện preview đã render kèm nút "Tải file .md" → người dùng bấm nút → trình duyệt/hệ điều hành tải về đúng nội dung markdown đang hiển thị dưới dạng file `.md`.

### Kịch bản chấp nhận

1. Hỏi AI "tạo giúp tôi file .md tổng hợp về Wails" (không có file đính kèm) → câu trả lời chứa heading/bảng/in đậm → khối trả lời hiện nút "Tải file .md"; bấm nút → tải về file `.md` có đúng nội dung markdown gốc (không phải HTML đã render).
2. Khối markdown đến từ luồng convert file đã upload (D-05, V-02 cũ) → vẫn hiện nút tải và tải đúng như trước (không bị ảnh hưởng bởi thay đổi).
3. Câu trả lời của AI là văn bản thuần, không có cú pháp markdown đáng kể (không heading/bảng/danh sách/in đậm...) → không bắt buộc hiện nút tải (tránh nút xuất hiện tràn lan ở mọi câu trả lời thông thường).

### Trường hợp biên

- Nội dung markdown rất ngắn (1 dòng) hoặc không có heading nào, chỉ có 1 câu in đậm — vẫn được coi là markdown nếu chứa cú pháp markdown nhận diện được.
- Nội dung markdown chứa ký tự đặc biệt trong tên file gợi ý (nếu có sinh tên file tự động) — tên file tải về không được chứa ký tự không hợp lệ cho hệ điều hành.
- Câu trả lời đang stream dở (chưa hoàn tất) — nút tải chỉ hiện sau khi câu trả lời đã hoàn tất, không hiện khi đang stream.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI hiện nút "Tải file .md" cho mọi khối nội dung trả lời của AI được nhận diện và render là markdown, không phân biệt nguồn gốc (từ file convert D-05 hay nội dung AI tự sinh theo yêu cầu chat).
- **FR-002**: Khi bấm nút "Tải file .md", hệ thống PHẢI tải về đúng nội dung markdown gốc (mã nguồn thô, không phải HTML đã render) của khối đang hiển thị.
- **FR-003**: Hành vi tải file của khối markdown đến từ luồng convert file đã upload (D-05) PHẢI giữ nguyên như trước, không bị thay đổi hay hỏng bởi tính năng này.
- **FR-004**: Nút tải CHỈ hiện sau khi câu trả lời của AI đã hoàn tất (không hiện khi đang stream dở).
- **FR-005**: Hệ thống PHẢI có quy tắc nhận diện nội dung "đủ là markdown" để quyết định hiện nút tải, tránh hiện nút cho mọi câu trả lời text thuần không có cấu trúc markdown đáng kể.

## Tiêu chí thành công

- **SC-001**: Hỏi AI tạo nội dung markdown bất kỳ không qua upload file → 100% các lần hiện đúng nút "Tải file .md" ở khối trả lời đó.
- **SC-002**: Nội dung file tải về khớp 100% với nội dung markdown gốc hiển thị trong khối trả lời (không lệch do xử lý qua lại HTML).
- **SC-003**: Không phát sinh hồi quy (regression) cho luồng tải file markdown đã convert từ file upload (D-05) — hành vi tải vẫn đúng như trước khi có thay đổi.

## Giả định

- "Markdown" ở đây được nhận diện dựa trên cùng cơ chế render hiện có (`sora-markdown-preview`, dùng `marked`); nội dung được coi là markdown khi component này được dùng để render khối đó.
- Tên file tải về có thể dùng tên mặc định chung (ví dụ theo pattern đã có ở D-05) nếu không có ngữ cảnh đặt tên cụ thể hơn; không bắt buộc sinh tên file thông minh từ nội dung.
- Phạm vi chỉ tác động giao diện Hỏi đáp (`HoiDapView.vue`) và component `sora-markdown-preview`, không thay đổi luồng gọi LLM hay dữ liệu lưu trữ ở backend.

## Ngoài phạm vi

- Không thay đổi cách nhận diện/convert file upload (D-05).
- Không thêm định dạng tải khác ngoài `.md` (ví dụ PDF, DOCX).
- Không thay đổi toggle "Xem preview / Xem mã nguồn" đã có (V-03), chỉ bổ sung nút tải đi kèm.
