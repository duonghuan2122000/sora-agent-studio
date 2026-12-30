# Tasks: K3-04 — Unwrap JSON lồng khi model tự bọc 2 lớp

- [X] T001 Thêm test `TestParseMessageContentJSONLongHaiLop` trong `app/core/internal/history/content_test.go`: tái hiện đúng cấu trúc lỗi thật từ log (lớp ngoài 1 block `text`, `Content` là fenced JSON mảng 1 block `text` khác) → kỳ vọng kết quả cuối là text thật của lớp trong, không còn JSON/fence thô
- [X] T002 Thêm test `TestParseMessageContentNhieuBlockLopNgoai_KhongUnwrapNham`: lớp ngoài có 2+ block hợp lệ (vd 1 `text` + 1 `file`) → kỳ vọng giữ nguyên, không cố unwrap thêm dù 1 trong các `Content` trông giống JSON
- [X] T003 Thêm test `TestParseMessageContentJSONHongKhongBiPha`: `Content` của block ngoài là `"[1,2,3]"` hoặc JSON mảng không đúng cấu trúc `MessageBlock` → kỳ vọng giữ nguyên `Content` gốc, không unwrap nhầm, không mất dữ liệu
- [X] T004 Chạy `go test ./internal/history/... -v -run TestParseMessageContent`, xác nhận 3 test mới FAIL (chưa sửa code) — đúng quy trình red trước khi green (T001/T002 pass ngay vì test biên trùng hành vi cũ; chỉ T001-nested FAIL như kỳ vọng)
- [X] T005 Sửa `app/core/internal/history/content.go`: tách helper `tryParseBlocks`, thêm vòng lặp unwrap tối đa `maxUnwrapDepth = 3` lớp theo `plan.md`
- [X] T006 Chạy lại `go test ./internal/history/... -v`, xác nhận toàn bộ test (3 test mới T001-T003 + test cũ `V2-01`/`V2-02`) đều pass — không hồi quy
- [X] T007 Chạy toàn bộ `go test ./...` trong `app/core` để xác nhận không hồi quy ở package khác, lưu tóm tắt vào `.specify/specs/K3-04/evidence/full-test-output.txt`
- [X] T008 Gộp bằng chứng vào `.specify/specs/K3-04/evidence/testcases.md` theo đúng định dạng chuẩn (mỗi task kiểm thử 1 mục: input/expected/actual/pass-fail) + log tổng kết
