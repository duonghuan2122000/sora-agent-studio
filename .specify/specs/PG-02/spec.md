# Đặc tả tính năng: FE loading + tải thêm lịch sử khi cuộn lên đầu khung chat

**Mã PBI**: PG-02
**Hạng mục lộ trình**: PG-02
**Ngày tạo**: 2026-12-30
**Trạng thái**: Nháp

## Mô tả tổng quan

Sau khi BE đổi sang phân trang (`PG-01`), màn Hỏi đáp mở một hội thoại dài chỉ nhận về 20 tin nhắn gần nhất nhưng chưa có cách xem lại tin nhắn cũ hơn, và việc tải tin nhắn vẫn hiện khung chat trống trước khi nội dung bất ngờ xuất hiện. Thêm trạng thái đang tải khi mở hội thoại, và tự động tải thêm tin nhắn cũ hơn khi người dùng cuộn lên đầu khung chat.

## Kịch bản & luồng người dùng

### Luồng chính

Given người dùng bấm mở một hội thoại đã lưu có nhiều tin nhắn,
When hệ thống đang tải nội dung hội thoại đó,
Then khung chat hiện trạng thái đang tải thay vì trống hoặc nhảy nội dung đột ngột; khi tải xong hiện đúng các tin nhắn gần nhất.

Given người dùng đang xem một hội thoại dài và còn tin nhắn cũ hơn chưa tải,
When người dùng cuộn lên đầu khung chat,
Then hệ thống tự động tải thêm tin nhắn cũ hơn và nối vào đầu danh sách, vị trí xem hiện tại trên màn hình không bị thay đổi (không nhảy lên/xuống).

### Kịch bản chấp nhận

1. Mở một hội thoại có trên 20 tin nhắn → thấy trạng thái đang tải trong lúc chờ, sau đó hiện đúng 20 tin nhắn gần nhất.
2. Cuộn lên đầu khung chat khi còn tin nhắn cũ hơn → tự động tải thêm tối đa 20 tin nhắn cũ hơn kế tiếp, nối vào đầu danh sách, vị trí cuộn hiện tại giữ nguyên (người dùng không bị "giật" lên/xuống).
3. Hội thoại đã tải hết tin nhắn cũ hơn → cuộn lên đầu không gọi tải thêm nữa (không có yêu cầu nào được gửi thêm).
4. Trong lúc đang tải thêm, cuộn lên đầu liên tục (nhiều sự kiện cuộn dồn dập) → chỉ có một lượt tải thêm diễn ra tại một thời điểm, không gọi chồng nhiều yêu cầu cùng lúc.

### Trường hợp biên

- Hội thoại có từ 20 tin nhắn trở xuống → mở lên không có trạng thái "còn tin cũ hơn", cuộn lên đầu không có hành vi tải thêm.
- Người dùng chuyển sang hội thoại khác hoặc bắt đầu phiên mới trong lúc đang tải thêm → không áp kết quả tải thêm (đã lỗi thời) vào hội thoại hiện tại.

## Yêu cầu chức năng

- **FR-001**: Hệ thống PHẢI hiện trạng thái đang tải trong lúc tải nội dung một hội thoại được chọn, thay cho khung chat trống hoặc nội dung xuất hiện đột ngột.
- **FR-002**: Hệ thống PHẢI tự động tải thêm tin nhắn cũ hơn khi người dùng cuộn lên đầu khung chat, nếu còn tin nhắn cũ hơn chưa tải.
- **FR-003**: Hệ thống PHẢI giữ nguyên vị trí xem hiện tại trên màn hình sau khi tải thêm tin nhắn cũ hơn (không làm người dùng mất vị trí đang đọc).
- **FR-004**: Hệ thống KHÔNG được gửi thêm yêu cầu tải khi đã hết tin nhắn cũ hơn.
- **FR-005**: Hệ thống KHÔNG được gửi chồng nhiều yêu cầu tải thêm cùng lúc.

## Tiêu chí thành công

- **SC-001**: Mở hội thoại dài → thấy trạng thái đang tải trước khi tin nhắn hiện ra.
- **SC-002**: Cuộn lên đầu khung chat (còn tin cũ hơn) → tự động nhận thêm tối đa 20 tin nhắn cũ hơn, vị trí cuộn không nhảy.
- **SC-003**: Hội thoại đã tải hết → cuộn lên đầu không phát sinh thêm yêu cầu tải.
- **SC-004**: Bộ test tự động (`vitest run`) qua.

## Giả định

- "Vị trí xem không nhảy" nghĩa là nội dung người dùng đang nhìn thấy trước khi tải thêm vẫn nằm đúng vị trí đó trên màn hình sau khi tin nhắn cũ hơn được chèn phía trên.
- Trạng thái đang tải khi mở hội thoại và khi tải thêm khi cuộn là hai trạng thái hiển thị riêng biệt (mở hội thoại: thay cả khung chat; tải thêm: chỉ thêm một chỉ báo nhỏ ở đầu danh sách), vì mục đích khác nhau (một thay toàn bộ nội dung, một chỉ bổ sung).

## Ngoài phạm vi

- Không đổi API `GetConversation`/hành vi BE (đã xong ở `PG-01`).
- Không đổi luồng gửi câu hỏi mới, luồng xử lý lỗi X-02, hay các tính năng khác của màn Hỏi đáp.
