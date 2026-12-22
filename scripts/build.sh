#!/usr/bin/env bash
# baili-work 一键构建入口（Linux / macOS）
# 兼容 macOS 自带 Bash 3.2 与 Linux Bash 4/5。
# 内部转发至 scripts/dev.sh build，支持全部构建参数。
#
# 用法：
#   ./scripts/build.sh                      仅构建
#   ./scripts/build.sh run                  构建后运行（等价 --run / -r）
#   ./scripts/build.sh package              构建并打包（等价 --package / -p / installer）
#   ./scripts/build.sh --arch arm64         指定 macOS 架构（arm64 / amd64 / universal）
#   ./scripts/build.sh --yes                Wails CLI 版本不一致时自动升级
#   ./scripts/build.sh -- -clean            透传额外参数给 wails build

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [ "${1:-}" = "-h" ] || [ "${1:-}" = "--help" ]; then
    cat <<'EOF'
baili-work 一键构建脚本（Linux / macOS）

用法：
  ./scripts/build.sh [选项] [-- <额外 wails build 参数>]

选项：
  run, --run, -r          构建完成后立即运行产物
  package, --package, -p  构建后打包到 build/Output/ 并生成 SHA256SUMS.txt
                          （macOS: DMG + ZIP；Linux: tar.gz 含 .desktop 与图标）
  installer, --installer  --package 的别名（兼容 Windows 习惯）
  --arch, -a <arch>       指定目标架构：arm64 | amd64 | universal（仅 macOS）
  -y, --yes               Wails CLI 版本不一致时自动升级，不进行交互询问
  -h, --help              显示本帮助并退出

示例：
  ./scripts/build.sh
  ./scripts/build.sh run
  ./scripts/build.sh package
  ./scripts/build.sh --arch amd64 --package
  ./scripts/build.sh -- -clean
EOF
    exit 0
fi

printf '\n========================================\n'
printf '  baili-work build\n'
printf '========================================\n'

set +e
bash "${SCRIPT_DIR}/dev.sh" build "$@"
EXIT_CODE=$?
set -e

if [ "${EXIT_CODE}" -ne 0 ]; then
    printf '\n[ERROR] 构建失败（退出码 %d）\n' "${EXIT_CODE}" >&2
    exit "${EXIT_CODE}"
fi

printf '\n[OK] 构建完成。\n'
