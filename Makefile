.PHONY: check check-fe check-be

# Build frontend trước vì app/core dùng go:embed all:frontend/dist
check: check-fe check-be

check-fe:
	cd app/ui && npm install && npm run build && npm run check

check-be:
	cd app/core && golangci-lint run ./... && go test ./...
