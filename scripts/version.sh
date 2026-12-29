#!/usr/bin/env bash
# In ra nội dung file VERSION ở root repo — nguồn phiên bản duy nhất.
# Dùng trong CI hoặc build local, ví dụ:
#   VERSION=$(./scripts/version.sh)
#   wails3 build -ldflags "-X main.version=${VERSION}"
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cat "${SCRIPT_DIR}/../VERSION"
