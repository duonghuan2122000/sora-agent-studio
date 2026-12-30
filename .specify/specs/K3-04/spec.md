# Đặc tả tính năng: Unwrap JSON lồng khi model tự bọc 2 lớp trong ParseMessageContent

**Mã PBI**: K3-04
**Hạng mục lộ trình**: K3-04
**Ngày tạo**: 2026-12-30
**Trạng thái**: Nháp

## Mô tả tổng quan

Bug report thực tế (trace qua `logs/llm.log`): một số model yếu (vd `google/gemma-4-e2b` qua LM Studio) đôi khi không tuân thủ đúng hợp đồng format 1 lớp JSON mảng block (`V2-02`) mà tự lồng thêm 1 lớp — trả về đúng cấu trúc ngoài hợp lệ `[{"type":"text","content":"...", "filename":"response.md"}]`, nhưng giá trị của field `content` bên trong lại chính là **một khối markdown code-fence chứa một mảng JSON hợp lệ khác** (model nhầm lẫn giữa "hướng dẫn format" và "nội dung cần trả lời", tự bọc output 2 lần). `ParseMessageContent` (`V2-02`) hiện chỉ unwrap đúng 1 lớp code-fence/JSON — khi gặp trường hợp lồng 2 lớp, nó parse thành công lớp ngoài (1 block `text` hợp lệ), nhưng `Content` của block đó lại là nguyên văn chuỗi JSON/code-fence lồng bên trong — hiển thị ra UI như một khối JSON thô, gây khó hiểu cho người dùng (ảnh chụp UI đính kèm bug report cho thấy rõ).

## Kịch bản & luồng người dùng

### Luồng chính

1. Model trả về content đã lồng 2 lớp JSON (lớp ngoài hợp lệ, field `content` của nó lại là 1 khối fenced JSON khác, cũng hợp lệ nếu parse tiếp).
2. `ParseMessageContent` phải nhận diện được tình huống này: sau khi parse lớp ngoài thành công và chỉ thu được **đúng 1 block `text`**, nếu `Content` của block đó tự nó cũng là JSON mảng block hợp lệ (có hoặc không bọc code-fence) → tiếp tục unwrap thêm 1 lớp, lấy block(s) từ lớp trong làm kết quả cuối cùng.
3. Người dùng nhìn thấy đúng nội dung text thật (vd "Tôi không truy cập trực tiếp vào internet...") trong bong bóng chat, không còn thấy JSON/code-fence thô.

### Kịch bản chấp nhận

1. **Given** `raw` là JSON mảng 1 phần tử `{"type":"text","content":"<fenced-json-mảng-1-phần-tử-text>","filename":"response.md"}` (đúng case log thật), **When** gọi `ParseMessageContent(raw)`, **Then** kết quả trả về là block(s) của **lớp trong cùng** (text thật, không còn ký tự `` ``` ``/`"type"`/`"content"` dư thừa).
2. **Given** `raw` hợp lệ đúng 1 lớp như hiện có (`V2-02`), **When** gọi `ParseMessageContent(raw)`, **Then** hành vi không đổi — không hồi quy test cũ (`TestParseMessageContentJSONBlockHopLe`, `TestParseMessageContentJSONBoKhoiFenceMarkdown`...).
3. **Given** `raw` là JSON mảng **nhiều phần tử** hợp lệ ở lớp ngoài (model trả đúng nhiều block thật, không lồng), **When** gọi `ParseMessageContent(raw)`, **Then** KHÔNG unwrap thêm (chỉ xét unwrap khi lớp ngoài có đúng 1 block `text` khả nghi là JSON lồng) — tránh hiểu nhầm nội dung text thật (tình cờ chứa chuỗi giống JSON) thành cần unwrap thêm.
4. **Given** `Content` của block ngoài trông giống JSON nhưng thực ra là JSON hỏng/không parse được thành mảng block hợp lệ (ví dụ người dùng/model vô tình gõ `[1,2,3]` hoặc đoạn code JSON minh hoạ trong câu trả lời), **When** gọi `ParseMessageContent(raw)`, **Then** giữ nguyên `Content` gốc (không unwrap), không làm hỏng nội dung hợp lệ.

### Trường hợp biên

- Lồng quá nhiều lớp (model lồng 3-4 lớp) — giới hạn số lần unwrap tối đa (vd 3 lớp) để tránh vòng lặp vô hạn hoặc tốn tài nguyên với input ác ý/hỏng.
- `Content` của block ngoài là chuỗi rỗng hoặc chỉ có khoảng trắng — không unwrap, không crash.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI tái hiện đúng tình huống lỗi thật (JSON lồng 2 lớp đúng như log) bằng test, và sau khi sửa, trả về đúng nội dung text thật của lớp trong cùng.
- **FR-002**: Hệ thống PHẢI chỉ xét unwrap thêm khi lớp ngoài parse ra **đúng 1 block duy nhất, loại `text`** — không áp dụng khi lớp ngoài đã có nhiều block hợp lệ (tránh phá hỏng trường hợp model trả đúng nhiều block thật).
- **FR-003**: Hệ thống PHẢI giới hạn số lần unwrap đệ quy (tối đa 3 lớp) để tránh vòng lặp vô hạn hoặc DoS nhẹ với input cố ý lồng sâu.
- **FR-004**: Hệ thống PHẢI giữ nguyên hành vi hiện có khi `Content` không phải JSON lồng hợp lệ (text thường, JSON hỏng, hoặc chuỗi tình cờ giống JSON nhưng không parse được thành mảng block) — không mất dữ liệu, không hồi quy (FR-004 gốc của `V2-02`).
- **FR-005**: Toàn bộ test hiện có của `content_test.go` (`V2-01`/`V2-02`) PHẢI tiếp tục pass sau khi sửa.

## Tiêu chí thành công

- **SC-001**: Chạy lại nguyên văn case log thật (content lồng 2 lớp đúng cấu trúc bug report) qua `ParseMessageContent` → kết quả là text thật, không còn ký tự JSON/code-fence dư thừa.
- **SC-002**: `go test ./internal/history/...` toàn bộ pass, bao gồm test mới tái hiện tình huống lỗi và test trường hợp biên (nhiều block ở lớp ngoài không bị unwrap nhầm, JSON hỏng không bị phá).
- **SC-003**: Không hồi quy — toàn bộ test cũ của `content_test.go` vẫn pass.

## Giả định

- Phạm vi chỉ sửa `ParseMessageContent` (`internal/history/content.go`), không đổi `SerializeMessageContent`, không đổi hợp đồng `MessageBlock`/`types.go`.
- Không cần sửa system prompt (`fileMarkerInstruction`) để "dạy" model đừng lồng JSON — đó là cải thiện phía prompt engineering, có thể làm riêng nếu cần, nhưng việc unwrap ở tầng parse là lớp phòng vệ chắc chắn hơn (không phụ thuộc việc model có tuân thủ hướng dẫn hay không) và đủ để giải quyết bug report.
- Message cũ đã lưu theo dạng lồng 2 lớp (nếu có, trong DB thật của người dùng) cũng được hưởng lợi từ fix này khi mở lại hội thoại, vì `ParseMessageContent` chạy lại mỗi lần đọc, không cần migration dữ liệu.

## Ngoài phạm vi

- Sửa system prompt để giảm khả năng model tự lồng JSON — cải tiến riêng, không thuộc `K3-04`.
- Các hạng mục khác của lane `K3` (`K3-05`).
