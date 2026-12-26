#!/usr/bin/env bash
set -euo pipefail

cd "$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
export GOTOOLCHAIN="${GOTOOLCHAIN:-auto}"

echo "正在启动 Compose 工坊开发模式（go tool mygo dev）..."
exec go tool mygo dev "$@"
