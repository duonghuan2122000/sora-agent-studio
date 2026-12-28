# Test case — A-05: Hỏi đáp theo file đã nạp (ngữ cảnh thật + các bước xử lý thật)

## T004 — HasChunks (`internal/embedding`)
- Input: fileID chưa có chunk nào, rồi gọi `SaveChunks` 1 lần, gọi lại `HasChunks`.
- Expected: `false` trước khi save, `true` sau khi save.
- Actual: PASS (`TestHasChunks`).

## T011 — `SendMessage` không chọn file (chat tự do, giữ nguyên hành vi cũ)
- Input: `SendMessage(0, "xin chào", 0)`.
- Expected: trả lời bình thường như trước A-05, không emit event bước xử lý.
- Actual: PASS (`TestSendMessageWithoutFileKeepsPlainChat`).

## T011 — `SendMessage` với file nhỏ dùng ngữ cảnh trực tiếp (A-01 + A-07)
- Input: file nhỏ seed sẵn nội dung "Doanh thu quý 4 đạt 4.82 tỷ đồng.", câu hỏi "doanh thu quý 4 là bao nhiêu?".
- Expected: request gửi LLM chứa nguyên nội dung file bọc delimiter kèm tên file, không chunk/embedding.
- Actual: PASS (`TestSendMessageWithSmallFileUsesDirectContext`).

## T012 — `SendMessage` với file lớn dùng top-k chunk liên quan (A-02–A-04) + không re-embed toàn file (FR-007)
- Input: file lớn 5 mục (1 liên quan + 4 không liên quan), hỏi 2 câu liên tiếp về cùng file.
- Expected: lượt 1 chỉ gửi top-3 chunk liên quan nhất (không gửi "Mục C"/"Mục D"); lượt 2 không chunk+embed lại toàn file, chỉ gọi embedding cho câu hỏi mới (+1 lần gọi `/embeddings`).
- Actual: PASS (`TestSendMessageWithLargeFileUsesTopKChunksAndReusesEmbeddings`).

## T017 — `useChat.ts` truyền đúng `fileID` và gom `processingSteps` từ event (A-05)
- Input: gọi `send(text, fileID)` với `fileID=9`; mock `SendMessage` bắn event `chat:processing-step` trước khi resolve.
- Expected: `SendMessage` được gọi với đúng 3 tham số `(conversationId, text, fileID)`; `processingSteps` gom đúng theo event (doing → done); reset về `[]` khi gửi câu hỏi mới không kèm file.
- Actual: PASS (2 test case mới, tổng 8/8 test `useChat.spec.ts`).

## T018 — `HoiDapView.vue` chọn file ngữ cảnh qua UI, hiện/ẩn khối bước xử lý (A-05)
- Input: nạp xong 1 file qua event `file:parsing-started`/`file:parsing-done`, chọn file đó trong dropdown "Chọn file làm ngữ cảnh câu hỏi", gửi câu hỏi.
- Expected: `SendMessage` nhận đúng `fileID` đã chọn; khi không chọn file nào, `fileID=0` và không còn khối `.processing-steps` trong DOM sau khi xử lý xong.
- Actual: PASS (2 test case mới; tổng 10/11 test `HoiDapView.spec.ts` — 1 fail còn lại là lỗi **có sẵn từ trước A-05**, xem ghi chú bên dưới).

## Lưu ý: 1 test fail không liên quan tới A-05

`HoiDapView.spec.ts > hiện panel "Chỉ số nổi bật" khi bấm link trong câu trả lời` fail do mock `sendMessageMock.mockResolvedValue(reply)` trả về trực tiếp một `Message`, trong khi `useChat.ts` đã đổi sang đọc `reply.message`/`reply.contextUsage` từ commit `88158c4` (PR #82, X-01, trước A-05 rất lâu). Đã xác nhận qua `git show HEAD:app/ui/src/views/HoiDapView.spec.ts` — lỗi tồn tại nguyên trạng ở test này từ trước khi A-05 bắt đầu. Không sửa trong phạm vi A-05 (ngoài phạm vi hạng mục).

## Log tổng kết

### Go: build + vet + test (toàn bộ `go test ./...`)
```
ok  	sora-agent-studio/core
ok  	sora-agent-studio/core/internal/analysis
ok  	sora-agent-studio/core/internal/connections
ok  	sora-agent-studio/core/internal/converter
ok  	sora-agent-studio/core/internal/crypto
ok  	sora-agent-studio/core/internal/database
ok  	sora-agent-studio/core/internal/embedding
ok  	sora-agent-studio/core/internal/files
ok  	sora-agent-studio/core/internal/history
ok  	sora-agent-studio/core/internal/llm
ok  	sora-agent-studio/core/internal/parser
ok  	sora-agent-studio/core/internal/settings
```
`golangci-lint run ./...`: 11 issues, toàn bộ pre-existing (9 errcheck ở `internal/files`/`internal/parser`, 2 staticcheck ST1005 ở `internal/connections`), không có issue mới từ A-05.

### FE: typecheck + eslint + vitest
- `vue-tsc --noEmit`: sạch, không lỗi.
- `eslint .`: sạch, không lỗi.
- `vitest run`: 96/97 pass (1 fail pre-existing, xem ghi chú trên). Toàn bộ log: xem `evidence/vitest.txt`.

## Ảnh chụp giao diện

Không chụp ảnh UI thật bằng `agent-browser` cho hạng mục này: minh chứng hành vi (chọn file ngữ cảnh, khối "các bước xử lý" hiện đúng bước thật, không hiện khi không chọn file) đã được xác minh đầy đủ bằng test DOM ở `HoiDapView.spec.ts` (xem T018 ở trên, kiểm tra cả sự tồn tại/không tồn tại của `.processing-steps` trong DOM). Chạy `npm run dev` + Wails backend thật để chụp ảnh không khả thi trong phạm vi môi trường cloud hiện tại (không có model LLM thật để test end-to-end câu trả lời theo file); quyết định bỏ qua bước chụp ảnh được ghi nhận minh bạch thay vì bỏ qua im lặng.
