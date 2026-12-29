# Bằng chứng: K-01 — Nhận diện URL trong câu hỏi

## File thêm

- `app/core/internal/webcrawl/detect.go` — `ExtractURL(text string) (string, bool)`: regex `https?://[^\s<>"']+` tìm URL đầu tiên, sau đó trim dấu câu/ngoặc đơn/vuông cuối (`.,;:!?)]}'"`) để không lẫn ký tự bao quanh vào URL.
- `app/core/internal/webcrawl/detect_test.go` — 6 test case.

## T002 — test case

```
TestExtractURL_UrlGiuaCau          — URL giữa câu, nhận diện đúng
TestExtractURL_KhongCoUrl          — câu thường, domain trần, email, scheme ftp:// → không nhận diện
TestExtractURL_NhieuUrl_LayCaiDau  — 2 URL trong câu → lấy đúng URL đầu tiên
TestExtractURL_DauCauCuoiCau       — URL cuối câu có dấu chấm → bỏ dấu chấm
TestExtractURL_TrongNgoac          — URL trong ngoặc đơn → bỏ dấu ngoặc
TestExtractURL_TrongNgoacKep       — URL trong ngoặc kép → không lẫn dấu ngoặc kép
```

Kết quả: `go test -tags gtk3 ./internal/webcrawl/... -v` → 6/6 PASS.

## T003 — toàn bộ `app/core`

```
go build -tags gtk3 ./...   → không lỗi
go test -tags gtk3 ./...    → toàn bộ package PASS (webcrawl mới, không phá package cũ)
go vet -tags gtk3 ./...     → không lỗi
golangci-lint run --build-tags gtk3 ./internal/webcrawl/...  → 0 issues
```

**SC-001/SC-002/SC-003 đạt**.

## FR → kết quả

- FR-001/FR-003 (nhận diện URL, URL đầu tiên khi có nhiều): `TestExtractURL_UrlGiuaCau`, `TestExtractURL_NhieuUrl_LayCaiDau`.
- FR-002 (không nhận diện domain trần/email/scheme khác): `TestExtractURL_KhongCoUrl`.
- FR-004 (loại bỏ dấu câu/ngoặc bao quanh): `TestExtractURL_DauCauCuoiCau`, `TestExtractURL_TrongNgoac`, `TestExtractURL_TrongNgoacKep`.
