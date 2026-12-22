#!/usr/bin/env bash
# BailiDesk 开发/构建启动脚本（Linux / macOS）
# 兼容 macOS 自带 Bash 3.2 与 Linux Bash 4/5。
#
# 功能（与 scripts/dev.ps1 / .github/workflows/build.yml 对齐）：
#   1. 检查配置与用户数据目录 ~/.bailidesk/；
#   2. 检查系统依赖（macOS: Xcode CLT；Linux: C 编译器 / pkg-config / GTK3 / WebKit2GTK）；
#   3. 检查 Go / Node.js / npm；
#   4. 检查 Wails CLI 是否与 go.mod 版本一致，不一致时可提示自动升级；
#   5. 缺失 frontend/node_modules 时自动执行 npm install；
#   6. 根据模式执行 `wails dev` 或 `wails build`（注入版本/Commit/构建时间），
#      可选 --package 打包（macOS: DMG + ZIP；Linux: tar.gz 含 .desktop 与图标）
#      及 --run 构建后运行。
#
# 用法：
#   ./scripts/dev.sh                          开发模式（默认）
#   ./scripts/dev.sh dev                      开发模式
#   ./scripts/dev.sh build                    构建生产版本
#   ./scripts/dev.sh build run                构建后运行（等价 --run / -r）
#   ./scripts/dev.sh build package            构建并打包（等价 --package / -p / installer）
#   ./scripts/dev.sh build --arch arm64       指定 macOS 架构（arm64 / amd64 / universal）
#   ./scripts/dev.sh build --yes              Wails CLI 版本不一致时自动升级
#   ./scripts/dev.sh build -- -clean          透传额外参数给 wails

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
cd "${PROJECT_ROOT}"

# 仅在交互终端且未设置 NO_COLOR 时启用 ANSI 颜色
if [ -t 1 ] && [ -z "${NO_COLOR:-}" ]; then
    C_CYAN=$'\033[36m'
    C_GREEN=$'\033[32m'
    C_YELLOW=$'\033[33m'
    C_RED=$'\033[31m'
    C_DIM=$'\033[90m'
    C_RESET=$'\033[0m'
else
    C_CYAN=''
    C_GREEN=''
    C_YELLOW=''
    C_RED=''
    C_DIM=''
    C_RESET=''
fi

write_step() {
    printf '\n%s==> %s%s\n' "${C_CYAN}" "$1" "${C_RESET}"
}

info() {
    printf '%s%s%s\n' "${C_GREEN}" "$1" "${C_RESET}"
}

dim() {
    printf '%s%s%s\n' "${C_DIM}" "$1" "${C_RESET}"
}

warn() {
    printf '%s%s%s\n' "${C_YELLOW}" "$1" "${C_RESET}"
}

err() {
    printf '%s%s%s\n' "${C_RED}" "$1" "${C_RESET}" >&2
}

has_cmd() {
    command -v "$1" >/dev/null 2>&1
}

STAGE_TMP=""
cleanup() {
    if [ -n "${STAGE_TMP}" ] && [ -d "${STAGE_TMP}" ]; then
        rm -rf "${STAGE_TMP}"
    fi
}
trap cleanup EXIT

print_usage() {
    cat <<'EOF'
BailiDesk 开发/构建启动脚本（Linux / macOS）

用法：
  ./scripts/dev.sh [dev|build] [选项] [-- <额外 wails 参数>]

模式：
  dev                     开发模式，启动 wails dev（默认）
  build                   构建生产版本，启动 wails build

选项（build 模式）：
  run, --run, -r          构建完成后立即运行产物
  package, --package, -p  构建后打包到 build/Output/ 并生成 SHA256SUMS.txt
  installer, --installer  --package 的别名（兼容 Windows 习惯）
  --arch, -a <arch>       指定目标架构：arm64 | amd64 | universal（仅 macOS）

通用选项：
  -y, --yes               Wails CLI 版本不一致时自动升级，不进行交互询问
  -h, --help              显示本帮助并退出

示例：
  ./scripts/dev.sh
  ./scripts/dev.sh build
  ./scripts/dev.sh build run
  ./scripts/dev.sh build package
  ./scripts/dev.sh build --arch amd64 --package
  ./scripts/dev.sh build -- -clean
EOF
}

# ---------------------------------------------------------------------------
# 参数解析（必须在系统检查之前执行，保证 --help 在任意平台可用）
# ---------------------------------------------------------------------------
MODE="dev"
MODE_SET=0
DO_RUN=0
DO_PACKAGE=0
TARGET_ARCH=""
AUTO_YES=0
EXTRA_WAILS_ARGS=()

while [ $# -gt 0 ]; do
    case "$1" in
        -h|--help)
            print_usage
            exit 0
            ;;
        dev|build)
            if [ "${MODE_SET}" -eq 1 ]; then
                err "错误：重复指定了运行模式 '$1'（当前已设为 '${MODE}'）。"
                exit 1
            fi
            MODE="$1"
            MODE_SET=1
            shift
            ;;
        run|--run|-r)
            DO_RUN=1
            shift
            ;;
        package|--package|-p|installer|--installer)
            DO_PACKAGE=1
            shift
            ;;
        --arch|-a)
            if [ $# -lt 2 ] || [ -z "${2:-}" ]; then
                err "错误：$1 需要指定架构参数（arm64 | amd64 | universal）。"
                exit 1
            fi
            TARGET_ARCH="$2"
            shift 2
            ;;
        --arch=*)
            TARGET_ARCH="${1#--arch=}"
            if [ -z "${TARGET_ARCH}" ]; then
                err "错误：--arch 需要指定架构参数（arm64 | amd64 | universal）。"
                exit 1
            fi
            shift
            ;;
        -y|--yes)
            AUTO_YES=1
            shift
            ;;
        --)
            shift
            while [ $# -gt 0 ]; do
                EXTRA_WAILS_ARGS[${#EXTRA_WAILS_ARGS[@]}]="$1"
                shift
            done
            ;;
        *)
            err "错误：未知参数 '$1'。运行 '$0 --help' 查看用法。"
            exit 1
            ;;
    esac
done

if [ -n "${TARGET_ARCH}" ]; then
    case "${TARGET_ARCH}" in
        arm64|amd64|universal)
            ;;
        *)
            err "错误：不支持的架构 '${TARGET_ARCH}'，可选值：arm64 | amd64 | universal。"
            exit 1
            ;;
    esac
fi

if [ "${MODE}" = "dev" ]; then
    if [ "${DO_RUN}" -eq 1 ]; then
        err "错误：--run / run 仅在 build 模式下可用。"
        exit 1
    fi
    if [ "${DO_PACKAGE}" -eq 1 ]; then
        err "错误：--package / package 仅在 build 模式下可用。"
        exit 1
    fi
    if [ -n "${TARGET_ARCH}" ]; then
        err "错误：--arch 仅在 build 模式下可用。"
        exit 1
    fi
fi

# ---------------------------------------------------------------------------
# 识别操作系统与主机架构
# ---------------------------------------------------------------------------
UNAME_S="$(uname -s)"
case "${UNAME_S}" in
    Darwin)
        HOST_OS="darwin"
        ;;
    Linux)
        HOST_OS="linux"
        ;;
    MINGW*|MSYS*|CYGWIN*)
        err "检测到 Windows 环境（${UNAME_S}）。"
        err "Windows 请使用 scripts/dev.cmd 或 scripts/build.cmd（或 PowerShell 执行 scripts/dev.ps1）。"
        exit 1
        ;;
    *)
        err "暂不支持的操作系统：${UNAME_S}（本脚本仅支持 Linux 与 macOS）。"
        exit 1
        ;;
esac

UNAME_M="$(uname -m)"
case "${UNAME_M}" in
    x86_64|amd64)
        HOST_ARCH="amd64"
        ;;
    arm64|aarch64)
        HOST_ARCH="arm64"
        ;;
    *)
        HOST_ARCH="${UNAME_M}"
        ;;
esac

BUILD_ARCH="${TARGET_ARCH:-${HOST_ARCH}}"

if [ "${HOST_OS}" = "linux" ]; then
    if [ "${BUILD_ARCH}" = "universal" ]; then
        err "错误：--arch universal 仅在 macOS 上支持。"
        exit 1
    fi
    if [ "${BUILD_ARCH}" != "${HOST_ARCH}" ]; then
        err "错误：Linux 暂不支持在本脚本中直接交叉编译（当前 ${HOST_ARCH}，目标 ${BUILD_ARCH}）。"
        err "Linux 跨架构构建需要目标架构的 GTK3 / WebKit2GTK sysroot，请参考 .github/workflows/build.yml。"
        exit 1
    fi
fi

# ---------------------------------------------------------------------------
# 1. 检查配置与用户数据目录（与 Go internal/config.Load 查找顺序一致）
# ---------------------------------------------------------------------------
write_step "检查配置与数据目录 ..."
USER_DATA_DIR="${HOME}/.bailidesk"
USER_CONFIG_PATH="${USER_DATA_DIR}/config.yaml"
ACTIVE_CONFIG=""
for candidate in \
    "${USER_CONFIG_PATH}" \
    "${PROJECT_ROOT}/config.yaml" \
    "${PROJECT_ROOT}/configs/config.yaml"
do
    if [ -f "${candidate}" ]; then
        ACTIVE_CONFIG="${candidate}"
        break
    fi
done

if [ -n "${ACTIVE_CONFIG}" ]; then
    info "配置文件：${ACTIVE_CONFIG}"
    if [ "${ACTIVE_CONFIG}" = "${USER_CONFIG_PATH}" ] && [ -f "${PROJECT_ROOT}/configs/config.yaml" ]; then
        dim "提示：已优先使用用户目录配置；项目内旧路径 configs/config.yaml 不会被加载。"
    fi
else
    warn "未找到已有配置文件，启动时将自动在用户目录生成默认配置：${USER_CONFIG_PATH}"
fi
info "数据目录：${USER_DATA_DIR}"

# ---------------------------------------------------------------------------
# 2. 检查平台系统依赖
# ---------------------------------------------------------------------------
WAILS_TAGS=""

print_linux_deps_help() {
    err "请先安装 GTK3 与 WebKit2GTK 4.1 开发依赖："
    err "  Ubuntu / Debian: sudo apt install pkg-config build-essential libgtk-3-dev libwebkit2gtk-4.1-dev"
    err "  Fedora:          sudo dnf install gcc-c++ pkgconf-pkg-config gtk3-devel webkit2gtk4.1-devel"
    err "  Arch Linux:      sudo pacman -S base-devel pkgconf gtk3 webkit2gtk-4.1"
}

write_step "检查平台系统依赖（${HOST_OS}/${HOST_ARCH}）..."
if [ "${HOST_OS}" = "darwin" ]; then
    if ! (has_cmd xcode-select && xcode-select -p >/dev/null 2>&1) && ! has_cmd clang; then
        err "未检测到 Xcode Command Line Tools。"
        err "请先执行：xcode-select --install"
        exit 1
    fi
    info "macOS 构建工具链就绪。"
    if [ "${MODE}" = "build" ]; then
        if [ ! -f "${PROJECT_ROOT}/build/appicon.png" ]; then
            err "缺少必要资源：build/appicon.png"
            exit 1
        fi
        if [ ! -f "${PROJECT_ROOT}/build/darwin/Info.plist" ]; then
            err "缺少必要资源：build/darwin/Info.plist"
            exit 1
        fi
    fi
else
    if ! has_cmd cc && ! has_cmd gcc && ! has_cmd clang; then
        err "未找到 C 编译器（cc / gcc / clang）。"
        print_linux_deps_help
        exit 1
    fi
    if ! has_cmd pkg-config; then
        err "未找到 pkg-config 命令。"
        print_linux_deps_help
        exit 1
    fi
    if ! pkg-config --exists gtk+-3.0; then
        err "未检测到 gtk+-3.0 开发库。"
        print_linux_deps_help
        exit 1
    fi
    GTK_VER="$(pkg-config --modversion gtk+-3.0 2>/dev/null || echo unknown)"
    if pkg-config --exists webkit2gtk-4.1; then
        WAILS_TAGS="webkit2_41"
        WK_VER="$(pkg-config --modversion webkit2gtk-4.1 2>/dev/null || echo unknown)"
        info "GTK3 ${GTK_VER} · WebKit2GTK ${WK_VER}（将使用 -tags webkit2_41）"
    elif pkg-config --exists webkit2gtk-4.0; then
        WAILS_TAGS=""
        WK_VER="$(pkg-config --modversion webkit2gtk-4.0 2>/dev/null || echo unknown)"
        warn "GTK3 ${GTK_VER} · WebKit2GTK ${WK_VER}（未检测到 4.1，将回退使用 4.0；新版发行版推荐安装 webkit2gtk-4.1）"
    else
        err "未检测到 webkit2gtk-4.1（或 webkit2gtk-4.0）开发库。"
        print_linux_deps_help
        exit 1
    fi
fi

# ---------------------------------------------------------------------------
# 3. 检查 Go 与 Node.js 工具链
# ---------------------------------------------------------------------------
write_step "检查 Go 与 Node.js 工具链 ..."
if ! has_cmd go; then
    err "未找到 go 命令，请先安装 Go 1.26+ 并加入 PATH。"
    exit 1
fi
info "go 就绪：$(go version 2>&1 | sed -n '1p')"

if ! has_cmd node || ! has_cmd npm; then
    err "未找到 node 或 npm 命令，请先安装 Node.js 18+ 并加入 PATH。"
    exit 1
fi
info "node $(node -v) · npm $(npm -v)"

# ---------------------------------------------------------------------------
# 4. 检查 Wails CLI（版本须与 go.mod 一致）
# ---------------------------------------------------------------------------
write_step "检查 Wails CLI ..."

WAILS_LIB_VER=""
if [ -f "${PROJECT_ROOT}/go.mod" ]; then
    WAILS_LIB_VER="$(awk '/wailsapp\/wails\/v2[[:space:]]+v[0-9]+\.[0-9]+\.[0-9]+/ { sub(/^v/, "", $2); print $2; exit }' "${PROJECT_ROOT}/go.mod")"
fi

if ! has_cmd wails; then
    FOUND_WAILS_DIR=""
    PROBE_DIRS=()
    GO_BIN="$(go env GOBIN 2>/dev/null || true)"
    if [ -n "${GO_BIN}" ]; then
        PROBE_DIRS[${#PROBE_DIRS[@]}]="${GO_BIN}"
    fi
    GO_PATH_RAW="$(go env GOPATH 2>/dev/null || true)"
    if [ -n "${GO_PATH_RAW}" ]; then
        OLD_IFS="${IFS}"
        IFS=':'
        for gp in ${GO_PATH_RAW}; do
            if [ -n "${gp}" ]; then
                PROBE_DIRS[${#PROBE_DIRS[@]}]="${gp}/bin"
            fi
        done
        IFS="${OLD_IFS}"
    fi
    PROBE_DIRS[${#PROBE_DIRS[@]}]="${HOME}/go/bin"

    for d in ${PROBE_DIRS[@]+"${PROBE_DIRS[@]}"}; do
        if [ -x "${d}/wails" ]; then
            FOUND_WAILS_DIR="${d}"
            break
        fi
    done

    if [ -n "${FOUND_WAILS_DIR}" ]; then
        PATH="${FOUND_WAILS_DIR}:${PATH}"
        export PATH
        warn "提示：已自动从 ${FOUND_WAILS_DIR} 加载 wails，建议将其加入 ~/.zshrc 或 ~/.bashrc 的 PATH。"
    fi
fi

if ! has_cmd wails; then
    err "未找到 wails 命令。"
    if [ -n "${WAILS_LIB_VER}" ]; then
        err "请先安装：go install github.com/wailsapp/wails/v2/cmd/wails@v${WAILS_LIB_VER}"
    else
        err "请先安装：go install github.com/wailsapp/wails/v2/cmd/wails@latest"
    fi
    err "并确保 \$(go env GOPATH)/bin 在 PATH 中。"
    exit 1
fi

get_wails_cli_version() {
    local raw first_line
    raw="$(wails version 2>&1 || true)"
    first_line="$(printf '%s\n' "${raw}" | sed -n '1p')"
    printf '%s\n' "${first_line}" | sed -nE 's/.*v?([0-9]+\.[0-9]+\.[0-9]+).*/\1/p'
}

CLI_VER="$(get_wails_cli_version)"
info "Wails CLI: v${CLI_VER:-unknown}"

if [ -n "${WAILS_LIB_VER}" ]; then
    info "go.mod 要求 wails 库版本: v${WAILS_LIB_VER}"
    if [ "${CLI_VER}" != "${WAILS_LIB_VER}" ]; then
        warn "  [!] 版本不一致：CLI 为 v${CLI_VER:-unknown}，go.mod 要求 v${WAILS_LIB_VER}。"
        warn "    Wails 要求 CLI 与库同版本，否则构建可能异常。"
        DO_UPGRADE=0
        if [ "${AUTO_YES}" -eq 1 ]; then
            DO_UPGRADE=1
        elif [ -t 0 ]; then
            printf '是否自动升级 CLI 到 v%s 并继续？(Y/n) ' "${WAILS_LIB_VER}"
            read -r reply || reply=""
            case "${reply}" in
                n|N|no|NO)
                    warn "已跳过升级。请手动执行后重试："
                    warn "  go install github.com/wailsapp/wails/v2/cmd/wails@v${WAILS_LIB_VER}"
                    printf '是否仍要以当前 CLI v%s 继续？(y/N) ' "${CLI_VER:-unknown}"
                    read -r force || force=""
                    case "${force}" in
                        y|Y|yes|YES)
                            ;;
                        *)
                            exit 1
                            ;;
                    esac
                    ;;
                *)
                    DO_UPGRADE=1
                    ;;
            esac
        else
            err "当前为非交互模式，请加 --yes 自动升级，或手动执行："
            err "  go install github.com/wailsapp/wails/v2/cmd/wails@v${WAILS_LIB_VER}"
            exit 1
        fi

        if [ "${DO_UPGRADE}" -eq 1 ]; then
            write_step "升级 Wails CLI 到 v${WAILS_LIB_VER} ..."
            if ! go install "github.com/wailsapp/wails/v2/cmd/wails@v${WAILS_LIB_VER}"; then
                err "CLI 升级失败。请手动执行："
                err "  go install github.com/wailsapp/wails/v2/cmd/wails@v${WAILS_LIB_VER}"
                exit 1
            fi
            hash -r 2>/dev/null || true
            CLI_VER="$(get_wails_cli_version)"
            if [ "${CLI_VER}" != "${WAILS_LIB_VER}" ]; then
                err "CLI 已安装但版本仍为 v${CLI_VER:-unknown}（期望 v${WAILS_LIB_VER}）。"
                err "请确认 \$(go env GOPATH)/bin 在 PATH 中，且排在旧版 wails 之前。"
                exit 1
            fi
            info "Wails CLI 已升级到 v${CLI_VER}。"
        fi
    fi
fi

# ---------------------------------------------------------------------------
# 5. 检查前端依赖
# ---------------------------------------------------------------------------
write_step "检查前端依赖 ..."
FRONTEND_DIR="${PROJECT_ROOT}/frontend"
if [ ! -d "${FRONTEND_DIR}/node_modules" ]; then
    warn "未检测到 frontend/node_modules，先安装依赖 ..."
    (cd "${FRONTEND_DIR}" && npm install)
    info "前端依赖安装完成。"
else
    info "前端依赖已存在，跳过安装。"
fi

has_extra_tags_flag() {
    local arg
    for arg in ${EXTRA_WAILS_ARGS[@]+"${EXTRA_WAILS_ARGS[@]}"}; do
        case "${arg}" in
            -tags|-tags=*|--tags|--tags=*)
                return 0
                ;;
        esac
    done
    return 1
}

# ---------------------------------------------------------------------------
# 6. 执行对应模式
# ---------------------------------------------------------------------------
if [ "${MODE}" = "dev" ]; then
    write_step "启动 wails dev（前端热重载）..."
    if [ "${HOST_OS}" = "linux" ] && [ -z "${DISPLAY:-}" ] && [ -z "${WAYLAND_DISPLAY:-}" ]; then
        warn "提示：未检测到 DISPLAY 或 WAYLAND_DISPLAY 环境变量，无图形界面环境下可能无法启动窗口。"
    fi
    dim "提示：修改 Go 导出方法后运行 'wails generate module' 刷新 TS 绑定。"

    WAILS_ARGS=()
    if [ "${HOST_OS}" = "linux" ] && [ -n "${WAILS_TAGS}" ] && ! has_extra_tags_flag; then
        WAILS_ARGS[${#WAILS_ARGS[@]}]="-tags"
        WAILS_ARGS[${#WAILS_ARGS[@]}]="${WAILS_TAGS}"
    fi
    for arg in ${EXTRA_WAILS_ARGS[@]+"${EXTRA_WAILS_ARGS[@]}"}; do
        WAILS_ARGS[${#WAILS_ARGS[@]}]="${arg}"
    done

    wails dev ${WAILS_ARGS[@]+"${WAILS_ARGS[@]}"}
    exit 0
fi

# build 模式
write_step "构建生产版本（${HOST_OS}/${BUILD_ARCH}）..."
BUILD_DIR="${PROJECT_ROOT}/build/bin"
OUTPUT_DIR="${PROJECT_ROOT}/build/Output"

APP_VERSION="$(node -p "require('./frontend/package.json').version")"
APP_COMMIT="$(git -C "${PROJECT_ROOT}" rev-parse --short HEAD 2>/dev/null || echo dev)"
APP_BUILDTIME="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
VERSION_PKG="github.com/bailicode/baili-desk/internal/version"
LDFLAGS="-s -w -buildid= -X ${VERSION_PKG}.Version=${APP_VERSION} -X ${VERSION_PKG}.Commit=${APP_COMMIT} -X ${VERSION_PKG}.BuildTime=${APP_BUILDTIME}"
dim "版本 ${APP_VERSION} · 提交 ${APP_COMMIT} · 构建时间 ${APP_BUILDTIME}"

WAILS_BUILD_ARGS=()
WAILS_BUILD_ARGS[${#WAILS_BUILD_ARGS[@]}]="-trimpath"
WAILS_BUILD_ARGS[${#WAILS_BUILD_ARGS[@]}]="-platform"
WAILS_BUILD_ARGS[${#WAILS_BUILD_ARGS[@]}]="${HOST_OS}/${BUILD_ARCH}"

if [ "${HOST_OS}" = "linux" ] && [ -n "${WAILS_TAGS}" ] && ! has_extra_tags_flag; then
    WAILS_BUILD_ARGS[${#WAILS_BUILD_ARGS[@]}]="-tags"
    WAILS_BUILD_ARGS[${#WAILS_BUILD_ARGS[@]}]="${WAILS_TAGS}"
fi

WAILS_BUILD_ARGS[${#WAILS_BUILD_ARGS[@]}]="-ldflags"
WAILS_BUILD_ARGS[${#WAILS_BUILD_ARGS[@]}]="${LDFLAGS}"

for arg in ${EXTRA_WAILS_ARGS[@]+"${EXTRA_WAILS_ARGS[@]}"}; do
    WAILS_BUILD_ARGS[${#WAILS_BUILD_ARGS[@]}]="${arg}"
done

if [ "${HOST_OS}" = "darwin" ]; then
    if [ "${BUILD_ARCH}" = "amd64" ] && [ "${HOST_ARCH}" = "arm64" ]; then
        dim "交叉编译 macOS Intel (amd64)：注入 -arch x86_64 CGO 参数"
        CGO_CFLAGS="${CGO_CFLAGS:+${CGO_CFLAGS} }-arch x86_64" \
        CGO_LDFLAGS="${CGO_LDFLAGS:+${CGO_LDFLAGS} }-arch x86_64" \
        GOFLAGS="${GOFLAGS:+${GOFLAGS} }-buildvcs=false" \
        wails build ${WAILS_BUILD_ARGS[@]+"${WAILS_BUILD_ARGS[@]}"}
    elif [ "${BUILD_ARCH}" = "arm64" ] && [ "${HOST_ARCH}" = "amd64" ]; then
        dim "交叉编译 macOS Apple Silicon (arm64)：注入 -arch arm64 CGO 参数"
        CGO_CFLAGS="${CGO_CFLAGS:+${CGO_CFLAGS} }-arch arm64" \
        CGO_LDFLAGS="${CGO_LDFLAGS:+${CGO_LDFLAGS} }-arch arm64" \
        GOFLAGS="${GOFLAGS:+${GOFLAGS} }-buildvcs=false" \
        wails build ${WAILS_BUILD_ARGS[@]+"${WAILS_BUILD_ARGS[@]}"}
    else
        GOFLAGS="${GOFLAGS:+${GOFLAGS} }-buildvcs=false" \
        wails build ${WAILS_BUILD_ARGS[@]+"${WAILS_BUILD_ARGS[@]}"}
    fi

    APP_BUNDLE="${BUILD_DIR}/BailiDesk.app"
    BIN_PATH="${APP_BUNDLE}/Contents/MacOS/BailiDesk"
    if [ ! -d "${APP_BUNDLE}" ] || [ ! -x "${BIN_PATH}" ]; then
        err "构建未生成预期的应用包：${APP_BUNDLE}"
        exit 1
    fi

    if [ -x /usr/libexec/PlistBuddy ] && [ -f "${APP_BUNDLE}/Contents/Info.plist" ]; then
        /usr/libexec/PlistBuddy -c "Set :CFBundleShortVersionString ${APP_VERSION}" "${APP_BUNDLE}/Contents/Info.plist"
        /usr/libexec/PlistBuddy -c "Set :CFBundleVersion ${APP_VERSION}" "${APP_BUNDLE}/Contents/Info.plist"
    fi
    if has_cmd xattr; then
        xattr -cr "${APP_BUNDLE}"
    fi
    if has_cmd codesign; then
        codesign --force --deep --sign - "${APP_BUNDLE}"
    fi

    info "构建完成！应用包：${APP_BUNDLE}"
    if [ "${DO_PACKAGE}" -eq 0 ]; then
        dim "提示：BailiDesk.app 为目录，跳过 build/bin/SHA256SUMS.txt；如需 DMG/ZIP 与校验清单请加 --package。"
    fi
else
    GOFLAGS="${GOFLAGS:+${GOFLAGS} }-buildvcs=false" \
    wails build ${WAILS_BUILD_ARGS[@]+"${WAILS_BUILD_ARGS[@]}"}

    BIN_PATH="${BUILD_DIR}/BailiDesk"
    if [ ! -x "${BIN_PATH}" ]; then
        err "构建未生成预期的可执行文件：${BIN_PATH}"
        exit 1
    fi

    info "构建完成！输出目录：${BUILD_DIR}"
    node "${PROJECT_ROOT}/scripts/generate-sha256.mjs" "${BUILD_DIR}/SHA256SUMS.txt" "${BUILD_DIR}"
fi

# ---------------------------------------------------------------------------
# 可选打包（build/Output）
# ---------------------------------------------------------------------------
if [ "${DO_PACKAGE}" -eq 1 ]; then
    mkdir -p "${OUTPUT_DIR}"
    STAGE_TMP="$(mktemp -d "${TMPDIR:-/tmp}/BailiDesk-pkg.XXXXXX")"

    if [ "${HOST_OS}" = "darwin" ]; then
        write_step "打包 macOS DMG 与 ZIP ..."
        if ! has_cmd hdiutil; then
            err "未找到 hdiutil 命令，无法生成 DMG。"
            exit 1
        fi
        if ! has_cmd ditto; then
            err "未找到 ditto 命令，无法生成 ZIP。"
            exit 1
        fi

        case "${BUILD_ARCH}" in
            arm64) ARCH_LABEL="Apple Silicon (arm64)" ;;
            amd64) ARCH_LABEL="Intel (amd64)" ;;
            universal) ARCH_LABEL="Universal (arm64 + amd64)" ;;
            *) ARCH_LABEL="${BUILD_ARCH}" ;;
        esac

        OUTPUT_NAME="BailiDesk-macos-${BUILD_ARCH}"
        APP_BUNDLE="${BUILD_DIR}/BailiDesk.app"
        cp -R "${APP_BUNDLE}" "${STAGE_TMP}/BailiDesk.app"
        for doc in LICENSE NOTICE DISCLAIMER.md THIRD_PARTY_NOTICES.md; do
            if [ -f "${PROJECT_ROOT}/${doc}" ]; then
                cp "${PROJECT_ROOT}/${doc}" "${STAGE_TMP}/"
            fi
        done
        ln -s /Applications "${STAGE_TMP}/Applications"

        cat > "${STAGE_TMP}/README.txt" <<EOF
百里工作台（BailiDesk）${APP_VERSION} - macOS (${ARCH_LABEL})
========================================
作者：百里觅码 (bailicode) | 主页：https://desk.bailicode.com | 邮箱：hi@bailicode.com
开源协议：Apache-2.0（详见 LICENSE 与 NOTICE）| 免责声明见 DISCLAIMER.md

1. 将 BailiDesk.app 拖入 Applications（应用程序）文件夹即可使用。
2. 首次打开若 macOS 提示“无法验证开发者”或“已损坏”，请在终端执行一次：
   xattr -cr /Applications/BailiDesk.app
   或右键 BailiDesk.app -> 打开。
3. 数据与配置统一保存在 ~/.bailidesk/，首次启动会自动生成默认 config.yaml。
EOF

        hdiutil create \
            -volname "百里工作台" \
            -srcfolder "${STAGE_TMP}" \
            -ov \
            -format UDZO \
            "${OUTPUT_DIR}/${OUTPUT_NAME}.dmg"

        # ditto 保留 macOS .app bundle 的权限、资源与代码签名
        ditto -c -k --sequesterRsrc --keepParent "${APP_BUNDLE}" "${OUTPUT_DIR}/${OUTPUT_NAME}.zip"

        rm -rf "${STAGE_TMP}"
        STAGE_TMP=""

        node "${PROJECT_ROOT}/scripts/generate-sha256.mjs" "${OUTPUT_DIR}/SHA256SUMS.txt" "${OUTPUT_DIR}"
        info "打包完成：${OUTPUT_DIR}/${OUTPUT_NAME}.dmg 与 ${OUTPUT_DIR}/${OUTPUT_NAME}.zip"
    else
        write_step "打包 Linux tar.gz ..."
        if ! has_cmd tar; then
            err "未找到 tar 命令，无法生成 tar.gz。"
            exit 1
        fi

        OUTPUT_NAME="BailiDesk-linux-${BUILD_ARCH}"
        STAGE_DIR="${STAGE_TMP}/${OUTPUT_NAME}"
        mkdir -p "${STAGE_DIR}"
        cp "${BUILD_DIR}/BailiDesk" "${STAGE_DIR}/BailiDesk"
        chmod +x "${STAGE_DIR}/BailiDesk"
        if [ -f "${PROJECT_ROOT}/build/appicon.png" ]; then
            cp "${PROJECT_ROOT}/build/appicon.png" "${STAGE_DIR}/BailiDesk.png"
        fi
        for doc in LICENSE NOTICE DISCLAIMER.md THIRD_PARTY_NOTICES.md; do
            if [ -f "${PROJECT_ROOT}/${doc}" ]; then
                cp "${PROJECT_ROOT}/${doc}" "${STAGE_DIR}/"
            fi
        done

        cat > "${STAGE_DIR}/BailiDesk.desktop" <<'EOF'
[Desktop Entry]
Name=百里工作台
GenericName=BailiDesk
Comment=本地优先桌面工作台
Exec=BailiDesk
Icon=BailiDesk
Terminal=false
Type=Application
Categories=Utility;Development;
StartupWMClass=BailiDesk
EOF

        cat > "${STAGE_DIR}/README.txt" <<EOF
百里工作台（BailiDesk）${APP_VERSION} - Linux (${BUILD_ARCH})
========================================
作者：百里觅码 (bailicode) | 主页：https://desk.bailicode.com | 邮箱：hi@bailicode.com
开源协议：Apache-2.0（详见 LICENSE 与 NOTICE）| 免责声明见 DISCLAIMER.md

1. 直接运行 ./BailiDesk 启动；系统需安装 GTK3 与 WebKit2GTK 4.1 运行库：
   Ubuntu / Debian: sudo apt install libgtk-3-0t64 libwebkit2gtk-4.1-0
   Fedora:          sudo dnf install gtk3 webkit2gtk4.1
   Arch Linux:      sudo pacman -S gtk3 webkit2gtk-4.1
2. 可选桌面快捷方式安装：
   cp BailiDesk ~/.local/bin/
   cp BailiDesk.png ~/.local/share/icons/BailiDesk.png
   cp BailiDesk.desktop ~/.local/share/applications/
3. 数据与配置统一保存在 ~/.bailidesk/，首次启动会自动生成默认 config.yaml。
EOF

        tar -C "${STAGE_TMP}" -czf "${OUTPUT_DIR}/${OUTPUT_NAME}.tar.gz" "${OUTPUT_NAME}"

        rm -rf "${STAGE_TMP}"
        STAGE_TMP=""

        node "${PROJECT_ROOT}/scripts/generate-sha256.mjs" "${OUTPUT_DIR}/SHA256SUMS.txt" "${OUTPUT_DIR}"
        info "打包完成：${OUTPUT_DIR}/${OUTPUT_NAME}.tar.gz"
    fi
fi

# ---------------------------------------------------------------------------
# 可选构建后运行
# ---------------------------------------------------------------------------
if [ "${DO_RUN}" -eq 1 ]; then
    write_step "运行构建产物 ..."
    if [ "${HOST_OS}" = "darwin" ]; then
        APP_BUNDLE="${BUILD_DIR}/BailiDesk.app"
        if has_cmd open; then
            open "${APP_BUNDLE}"
        else
            "${APP_BUNDLE}/Contents/MacOS/BailiDesk"
        fi
    else
        if [ -z "${DISPLAY:-}" ] && [ -z "${WAYLAND_DISPLAY:-}" ]; then
            warn "提示：未检测到 DISPLAY 或 WAYLAND_DISPLAY 环境变量，无图形界面环境下可能无法启动窗口。"
        fi
        "${BUILD_DIR}/BailiDesk"
    fi
fi
