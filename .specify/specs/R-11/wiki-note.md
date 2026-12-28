# Wiki note — R-11 (ghi bổ sung khi gộp batch, agent không tạo file này)

Đã làm: Sửa text câu trả lời AI hiển thị căn giữa thay vì căn trái.

Root cause: không nằm ở `sora-chat-bubble.scss` hay `.sora-hoi-dap__markdown` (không có rule
`text-align: center` ở đây) — mà ở `app/ui/src/style.css`, file template mặc định còn sót lại từ
lúc scaffold Vite/Wails, đặt `text-align: center` trên `html` và `#app`, cascade xuống toàn bộ
text con. Các phần tử như `.sora-hoi-dap__history-item` đã tự override `text-align: left` nên
không bị ảnh hưởng, nhưng bong bóng trả lời AI và nội dung markdown render thì không có override
nên bị kế thừa center.

File code chính: `app/ui/src/style.css` (xóa 2 dòng `text-align: center;`).

Quyết định/quy tắc mới: xóa hẳn rule thay vì đổi thành `left` (mặc định trình duyệt vốn đã là
left — tránh thêm rule thừa). Không đụng `sora-drag-overlay`/`sora-dropzone` (các nơi dùng
`text-align: center` hợp lệ cho overlay).

Trang wiki nên cập nhật: `wiki/pages/kien-truc-ky-thuat.md` (ghi chú `style.css` là file template
scaffold còn sót rule toàn cục, cẩn thận khi style mới bị cascade từ đây) và
`wiki/pages/man-hinh-hoi-dap-cai-dat.md` (mục Đã hoàn thành).
