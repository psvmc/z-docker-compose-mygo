#!/usr/bin/env bash
set -euo pipefail

cd "$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

export GOTOOLCHAIN="${GOTOOLCHAIN:-auto}"
if [ -z "${MYGO_UPDATER_PRIVATE_KEY:-}" ] && [ -f "mygo-update.key" ]; then
  MYGO_UPDATER_PRIVATE_KEY="$(tr -d '\r\n' < mygo-update.key)"
  export MYGO_UPDATER_PRIVATE_KEY
fi
DEFAULT_PLATFORMS="${BUILD_PLATFORMS:-windows/amd64,darwin/universal,linux/amd64}"

echo "============================================================"
echo "  Compose 工坊 · Release 打包脚本"
echo "  输出目录：dist（由 mygo.json 的 out 字段指定）"
echo "  默认平台：${DEFAULT_PLATFORMS}"
echo "============================================================"

if [ "$#" -eq 0 ]; then
  echo "正在执行：go tool mygo build -platform ${DEFAULT_PLATFORMS}"
  if ! go tool mygo build -platform "${DEFAULT_PLATFORMS}"; then
    echo "[失败] 打包失败，请查看上方错误日志。" >&2
    exit 1
  fi
else
  echo "正在按自定义参数执行：go tool mygo build $*"
  if ! go tool mygo build "$@"; then
    echo "[失败] 打包失败，请查看上方错误日志。" >&2
    exit 1
  fi
fi

if [ ! -d "dist" ]; then
  echo "[失败] 未找到输出目录 dist，请检查 mygo.json 中的 out 配置。" >&2
  exit 1
fi

echo ""
echo "[成功] 打包完成，产物位于 dist 目录："
ls -la dist
echo "Windows 安装包使用内置 NSIS：当前用户安装（无需管理员权限），升级自动沿用原安装目录。"
echo "macOS DMG 在 macOS 主机上生成；完整三平台安装包由 GitHub Actions 自动构建并发布。"
