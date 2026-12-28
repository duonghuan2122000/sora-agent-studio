# Spec R-12

**Mã PBI**: R-12
**Hạng mục lộ trình**: R-12

Hạng mục lộ trình R-12: Khi câu trả lời AI đang stream (R-09), khung chat (`.sora-hoi-dap__chat`)
không tự cuộn xuống theo nội dung mới nhất đang hiện dần — người dùng phải tự cuộn tay mới thấy
được đoạn text mới nhất.

- Phạm vi: FE, 1 giờ, phụ thuộc R-09 (✅).
- Phạm vi chỉ gồm đúng hạng mục này, làm xong dưới 4 giờ.
- Tiêu chí xong: Hỏi 1 câu có câu trả lời dài → trong lúc đang stream, khung chat tự động cuộn
  xuống theo từng đoạn mới xuất hiện để luôn thấy được phần text mới nhất, không cần cuộn tay;
  nếu người dùng chủ động cuộn lên xem lại tin nhắn cũ trong lúc đang stream, không bị tự động
  kéo ngược xuống dưới.

Không có điểm cần làm rõ — chế độ gọn.
