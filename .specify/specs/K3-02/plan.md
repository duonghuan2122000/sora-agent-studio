# Kế hoạch triển khai: K3-02 — Sửa lỗi chọn sai vùng nội dung khi crawl trang nhiều liên kết chéo

File thêm/sửa:
- `app/core/internal/webcrawl/extract.go` — đổi hệ số phạt link trong `pickContentRoot`: `score := textLen - 2*linkLen` → `score := textLen - linkLen` (giảm từ 2x xuống 1x), **và** bỏ `"body"` khỏi `candidateTags` (phát sinh khi chạy test: với công thức 1x, `body` — luôn là superset của mọi candidate — dễ hoà/thắng candidate con cụ thể chỉ vì cộng dồn thêm nội dung không liên quan; `body` chỉ còn dùng ở nhánh fallback cuối). Sửa chú thích comment cho khớp.
- `app/core/internal/webcrawl/extract_test.go` — thêm test case mô phỏng đúng tình huống lỗi thật (khối nội dung dài có link chéo hợp lệ thắng khối phụ ngắn không link).

Quyết định kỹ thuật chính (đã xác minh bằng điều tra thật, xem `.specify/specs/K3-02/evidence/dieu-tra.md`):
- Đã fetch thật `https://www.w3schools.com/html/` (200 OK) và dump điểm từng candidate: `div#main` (nội dung bài học thật, text=1599, link=742) chỉ đạt điểm 115 với công thức `2x`, thua `div.ws-hide-on-logged-in` (quảng cáo, text=414, link=10, điểm 394) → thuật toán chọn sai.
- Với công thức `1x`: `div#main`/`div.w3-row` đạt điểm 857, thắng rõ ràng mọi candidate khác (cao nhất tiếp theo là 404) → chọn đúng.
- Đã kiểm tra lại test sidebar-đánh-lừa hiện có (`TestExtractMarkdown_KhongBiSidebarDanhLua`): với sidebar toàn `<li><a>...</a></li>` (không có text ngoài `<a>`), `textLen == linkLen` → điểm `1x` = 0, vẫn thua nội dung thật có điểm dương — không hồi quy.
- Không đổi hợp đồng hàm (`pickContentRoot`, `contentScoreText`, `ExtractMarkdown` giữ nguyên chữ ký) — chỉ đổi 1 hằng số trong công thức, rủi ro thấp, không cần tách interface/config.

Rủi ro/điểm cần lưu ý:
- Một trang có sidebar/nav dạng `<div>` nhưng mỗi `<li>` còn thêm ký tự ngoài `<a>` (ví dụ icon text, badge "mới") có thể không còn `textLen == linkLen` tuyệt đối — chấp nhận rủi ro này (vẫn tốt hơn hiện trạng), không cần thuật toán phức tạp hơn (ponytail: giữ công thức tuyến tính đơn giản, nâng cấp sang mô hình mật độ/ratio nếu phát sinh case sai mới).
- Không sửa `minCrawledContentLen`/ngưỡng `K-08` — ngoài phạm vi.
