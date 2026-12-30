# Kế hoạch triển khai: K3-04 — Unwrap JSON lồng khi model tự bọc 2 lớp

File thêm/sửa:
- `app/core/internal/history/content.go` — sửa `ParseMessageContent`: sau khi parse lớp ngoài thành công, nếu kết quả là **đúng 1 block** loại `text`, thử parse tiếp `Content` của block đó qua đúng logic hiện có (jsonFenceRe + json.Unmarshal) — nếu ra `>0` block hợp lệ, thay kết quả bằng lớp trong và lặp lại (tối đa `maxUnwrapDepth = 3` lần tổng cộng, tính cả lớp ngoài, để tránh vòng lặp vô hạn). Nếu lớp trong không parse được (JSON hỏng/không phải mảng block), giữ nguyên lớp hiện tại, dừng vòng lặp, trả về bình thường.
- `app/core/internal/history/content_test.go` — thêm test case tái hiện đúng tình huống lỗi thật (JSON lồng 2 lớp theo log) + test trường hợp biên (nhiều block lớp ngoài không bị unwrap nhầm, nội dung text tình cờ giống JSON nhưng hỏng không bị phá).

Quyết định kỹ thuật chính:
- Tách logic "thử parse 1 lớp" hiện có (dòng `candidate := raw; nếu khớp jsonFenceRe...; json.Unmarshal`) thành helper nội bộ `tryParseBlocks(s string) ([]types.MessageBlock, bool)` tái dùng cho cả lớp ngoài lẫn vòng lặp unwrap — tránh lặp code, không đổi hành vi parse 1 lớp hiện có.
- Vòng lặp unwrap: `for i := 0; i < maxUnwrapDepth-1; i++ { if len(blocks) != 1 || blocks[0].Type != types.BlockTypeText { break }; inner, ok := tryParseBlocks(blocks[0].Content); if !ok { break }; blocks = inner }` — điều kiện dừng tự nhiên khi lớp trong không còn là JSON hợp lệ hoặc có nhiều block.
- Không đổi nhánh `legacyFileMarkerRe`/fallback text thường — chỉ chèn thêm vòng lặp unwrap ngay sau chỗ parse lớp ngoài thành công hiện tại.

Rủi ro/điểm cần lưu ý:
- `maxUnwrapDepth = 3` là hằng số cố định trong file, không cấu hình được (ponytail: đủ dùng cho case thực tế quan sát được — lồng 2 lớp — chừa dư 1 lớp; nếu phát sinh case lồng sâu hơn thật, nâng hằng số này, không cần thiết kế config phức tạp ngay).
- Phải đảm bảo không unwrap nhầm khi `Content` của block ngoài tình cờ là mảng JSON hợp lệ nhưng KHÔNG đúng cấu trúc `MessageBlock` (ví dụ `[1,2,3]`) — `json.Unmarshal` vào `[]types.MessageBlock` sẽ lỗi hoặc ra block rỗng/không hợp lệ (`Type` rỗng) trong trường hợp này, cần kiểm tra thêm `len(inner) > 0` và có thể cả `inner[0].Type != ""` để chắc chắn là block thật, không phải JSON mảng số/chuỗi trùng hợp.
