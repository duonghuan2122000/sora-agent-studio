# Danh sách Task: Khung dự án Wails (Go + Vue)

**Mã PBI**: N-01
**Nguồn**: plan.md, spec.md

## Pha 1: Setup

- [x] T001 Khởi tạo project Wails tạm ngoài repo: `wails init -n sora-agent-studio -t vue-ts -d <scratchpad>/sora-init`
- [x] T002 Chuyển file Go từ template (`go.mod`, `main.go`, `app.go`, `wails.json`) vào `app/core/` và đặt `frontend:dir` = `../ui` trong `app/core/wails.json`
- [x] T003 Chuyển phần frontend từ template (`package.json`, `vite.config.ts`, `tsconfig.json`, `index.html`, `src/`) vào `app/ui/`
- [x] T004 Đặt tên Go module và phiên bản Go trong `app/core/go.mod` cho khớp tên dự án
- [x] T005 [P] Tạo thư mục giữ chỗ có `.gitkeep`: `app/core/internal/`, `app/core/pkg/`, `app/ui/src/components/`, `app/ui/src/views/`, `app/ui/src/styles/`, `app/ui/src/shared/`
- [x] T006 Xoá `app/core/.gitkeep` và `app/ui/.gitkeep` sau khi đã có file thật
- [x] T007 Cài phụ thuộc frontend: `cd app/ui && npm install`

## Pha 2: Foundational

- [x] T008 Kiểm tra `app/core/wails.json` có đủ `frontend:install`, `frontend:build`, `frontend:dev:serverUrl` trỏ đúng tới `app/ui`
- [x] T009 Kiểm tra `app/ui/tsconfig.json` bật `"strict": true`, chỉnh cho khớp `docs/cong-nghe.md` mục 7

## Pha 3: Kiểm chứng (FR-004, FR-005, SC-001..003)

- [x] T010 Build production: `cd app/core && wails build 2>&1 | tee ../../.specify/specs/N-01/evidence/build.log | tail -40`, mã thoát phải là 0
- [x] T011 Chạy dev trên màn hình ảo: `cd app/core && xvfb-run -a timeout 60 wails dev 2>&1 | tee ../../.specify/specs/N-01/evidence/dev.log | tail -40`, không panic, không lỗi nghiêm trọng, thoát sạch khi hết thời gian
- [x] T012 Kiểm tra cấu trúc thư mục khớp plan: `find app -maxdepth 3 -not -path '*/node_modules*' | sort > .specify/specs/N-01/evidence/tree.txt`
- [x] T013 Chụp ảnh cửa sổ trống trên màn hình ảo, lưu `.specify/specs/N-01/evidence/screenshot.png` nếu công cụ chụp khả dụng; nếu không, ghi lý do vào evidence/README.md
- [x] T014 Ghi `.specify/specs/N-01/evidence/README.md`: các lệnh đã chạy, kết quả từng lệnh, giới hạn (không kiểm chứng Windows/macOS)

## Pha cuối: Polish & Cross-cutting

- [x] T015 Rà `git status`: chỉ còn các thay đổi dự kiến trong `app/`, `.specify/`, `docs/lo-trinh.md`; không để file build/node_modules bị commit
- [x] T016 Xoá thư mục tạm `<scratchpad>/sora-init` sau khi chuyển xong

## Sơ đồ phụ thuộc

T001 → T002 → T003 → T004 → T005 → T006 → T007 → T008 → T009 → T010 → T011 → T012 → T013 → T014 → T015 → T016

T005 có thể làm song song với T002–T004 vì khác thư mục.

## Chiến lược triển khai

- Hạng mục chỉ có một lát cắt: làm hết Setup, rồi kiểm chứng, không tách MVP.
