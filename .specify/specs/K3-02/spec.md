# Đặc tả tính năng: Sửa lỗi chọn sai vùng nội dung khi crawl trang có nhiều liên kết chéo (vd w3schools.com)

**Mã PBI**: K3-02
**Hạng mục lộ trình**: K3-02
**Ngày tạo**: 2026-12-30
**Trạng thái**: Nháp

## Mô tả tổng quan

Người dùng báo lỗi: hỏi về `https://www.w3schools.com/html/` thì AI trả lời như chưa hề crawl được trang ("không có khả năng truy cập internet"). Đã xác nhận ở `K3-01` rằng bước nhận diện URL không phải nguyên nhân. Điều tra trực tiếp (gọi `Fetch` + `ExtractMarkdown` thật với URL này) cho thấy: **fetch thành công (HTTP 200, 280KB)**, **vượt ngưỡng `K-08`** (trích được 452 ký tự, trên ngưỡng 200), nhưng nội dung trích ra **hoàn toàn sai** — là một khối quảng cáo "Tạo tài khoản W3Schools" (`div.ws-hide-on-logged-in`) thay vì nội dung bài học HTML thật (nằm trong `div#main`, có 1599 ký tự text). Mô hình nhận được "ngữ cảnh" vô nghĩa này nên trả lời như không biết gì về trang, đúng như người dùng mô tả.

Nguyên nhân gốc: thuật toán chấm điểm chọn vùng nội dung chính kiểu Readability (`K-09`, hàm `pickContentRoot`/`contentScoreText` trong `internal/webcrawl/extract.go`) dùng công thức `score = textLen - 2*linkLen`. Với các trang tài liệu/tutorial có nhiều liên kết chéo hợp lệ ngay trong nội dung chính (ví dụ "Try it Yourself", link sang bài liên quan — rất phổ biến ở w3schools và các trang doc/tutorial khác), hệ số phạt `2x` quá nặng khiến vùng nội dung thật bị trừ điểm sâu (ví dụ `div#main`: text=1599, link=742 → điểm chỉ còn 115), thấp hơn một khối quảng cáo nhỏ không có link nào (text=414, link=10 → điểm 394) — thuật toán chọn nhầm khối quảng cáo làm "nội dung chính".

## Kịch bản & luồng người dùng

### Luồng chính

1. Người dùng hỏi về một URL là trang tài liệu/tutorial có nhiều liên kết chéo hợp lệ trong nội dung chính (vd w3schools, MDN, Wikipedia có nhiều link nội bộ).
2. Hệ thống crawl trang, chọn đúng vùng nội dung chính (chứa bài viết/bài học thật), không chọn nhầm sang khối quảng cáo/khuyến mãi/sidebar nhỏ không liên quan.
3. Model nhận được nội dung đúng của trang, trả lời dựa trên nội dung đó thay vì nói không truy cập được.

### Kịch bản chấp nhận

1. **Given** HTML thật của `https://www.w3schools.com/html/` (hoặc cấu trúc tương tự: 1 khối nội dung chính dài có nhiều link nội bộ + 1 khối quảng cáo/khuyến mãi ngắn không có link), **When** gọi `ExtractMarkdown`, **Then** kết quả trả về chứa nội dung bài học HTML thật (ví dụ nhắc tới "HTML", "tag", "element"...), không phải nội dung quảng cáo "tạo tài khoản"/"đăng ký".
2. **Given** HTML mẫu y hệt test `TestExtractMarkdown_KhongBiSidebarDanhLua` đã có (sidebar toàn link ngắn vs. nội dung thật không link), **When** gọi `ExtractMarkdown` sau khi sửa công thức điểm, **Then** vẫn chọn đúng nội dung thật, không bị sidebar đánh lừa — không hồi quy.
3. **Given** HTML mẫu có khối nội dung chính dài, chứa nhiều đoạn văn thật xen lẫn một số liên kết hợp lệ (mô phỏng "Try it Yourself"/link bài liên quan), và một khối phụ ngắn không có link nào, **When** gọi `ExtractMarkdown`, **Then** chọn khối nội dung chính (dài hơn, có giá trị thông tin thật) thay vì khối phụ ngắn chỉ vì nó có điểm "sạch" hơn do không có link.

### Trường hợp biên

- Trang có khối sidebar/nav dạng `<div>` (không phải thẻ `<nav>`) chứa toàn danh sách link ngắn — vẫn phải bị loại, không được thắng do công thức điểm mới nới lỏng quá tay.
- Trang không có cấu trúc rõ ràng (không `main`/`article`/`div` đáng kể) — vẫn phải giữ hành vi fallback hiện có (`body`), không crash.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI chọn đúng vùng nội dung chính của `https://www.w3schools.com/html/` (hoặc HTML có cấu trúc tương đương), ưu tiên khối có nhiều nội dung thật (nhiều đoạn văn/heading/danh sách) hơn một khối quảng cáo/khuyến mãi ngắn, kể cả khi khối nội dung chính có nhiều liên kết chéo hợp lệ bên trong.
- **FR-002**: Hệ thống PHẢI tiếp tục loại đúng các khối sidebar/nav dạng danh sách link thuần (không có nội dung thật ngoài link) — không hồi quy hành vi đã có từ `K-09`.
- **FR-003**: Thay đổi công thức chấm điểm phải áp dụng chung cho mọi trang (không hard-code riêng cho domain `w3schools.com`) — đây là lỗi thuật toán chung, ảnh hưởng mọi trang tài liệu/tutorial có cấu trúc tương tự, không phải lỗi chỉ riêng 1 site.
- **FR-004**: Toàn bộ test hiện có của `extract_test.go` (`K-03`/`K-09`) PHẢI tiếp tục pass sau khi sửa.

## Tiêu chí thành công

- **SC-001**: Chạy lại fetch + extract thật với `https://www.w3schools.com/html/` → nội dung trích ra chứa từ khóa thuộc về bài học HTML thật (ví dụ "HTML", thẻ, phần tử), không còn là nội dung quảng cáo đăng ký tài khoản.
- **SC-002**: `go test ./internal/webcrawl/...` toàn bộ pass, bao gồm test mới mô phỏng đúng tình huống lỗi (nội dung thật nhiều link chéo vs. khối phụ không link).
- **SC-003**: Không hồi quy — test sidebar-đánh-lừa (`K-09`) và mọi test cũ của làn `K` vẫn pass.

## Giả định

- Phạm vi hạng mục này chỉ sửa thuật toán chọn vùng nội dung (`pickContentRoot`/`contentScoreText`), không đổi hợp đồng `ExtractMarkdown`/`Fetch`, không đổi ngưỡng `minCrawledContentLen` (`K-08`).
- Không cần fetch mạng thật trong unit test tự động (không ổn định, phụ thuộc mạng) — dùng HTML mẫu rút gọn mô phỏng đúng cấu trúc đã quan sát được từ trang thật (khối nội dung dài nhiều link + khối phụ ngắn không link) làm test case chính; việc xác nhận SC-001 với trang thật làm thủ công 1 lần khi implement, ghi lại bằng chứng trong evidence, không đưa vào bộ test tự động chạy CI.
- Giữ nguyên hướng tiếp cận "điểm mật độ nội dung" của `K-09` (không chuyển sang thuật toán khác/port Readability đầy đủ) — chỉ điều chỉnh hệ số phạt link cho hợp lý hơn.

## Ngoài phạm vi

- Sửa đường xử lý lỗi `SendMessage`/`buildURLContextMessages` khi crawl lỗi — thuộc `K3-03`.
- Sửa lỗi hiển thị JSON thô trong bong bóng chat — thuộc `K3-04`.
- Hỗ trợ render JavaScript (SPA) — đã xác định ngoài phạm vi từ `K-08`.
