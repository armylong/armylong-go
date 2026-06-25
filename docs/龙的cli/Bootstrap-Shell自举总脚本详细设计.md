# Bootstrap Shell 自举总脚本详细设计

## 定位

Bootstrap Shell 是用户 `curl | bash` 下载执行的第一层脚本，负责检测平台、下载 Agent 二进制、启动并守护 Agent 进程。

## 整体流程

```
curl -fsSL https://xxx/api/bootstrap | bash -s -- [参数]
       │
       ▼
  解析参数
       │
       ▼
  检测平台 (OS + Arch)
       │
       ▼
  检查本地是否已有二进制
       │
       ├── 没有 → 下载
       └── 有 → 检查版本，过期则更新
       │
       ▼
  启动 Agent（透传 --server 和 --token）
       │
       ▼
  监听退出码
       ├── 0  → 正常退出，脚本结束
       ├── 42 → 下载新版本，重新启动（不带 --token，Agent 从本地文件读取）
       ├── 43 → 直接重新启动
       └── 其他 → 等待后重新启动
```

## 参数设计

通过 `bash -s --` 传入，避免在 URL 中暴露敏感信息。

| 参数 | 必填 | 说明 |
|------|------|------|
| --server | 是 | 服务端地址，如 `wss://xxx.com` |
| --token | 否 | 认证 Token，首次安装时由 Web 页面生成的命令带上；不传则 Agent 从本地文件读取或走浏览器授权 |
| --install-dir | 否 | 安装目录，默认 `~/.armylong` |

示例：

```bash
# 首次安装：Web 页面生成的命令，带 token
curl -fsSL https://xxx/api/bootstrap | bash -s -- --server=wss://xxx.com --token=abc123

# 后续 Bootstrap 重启 Agent 时不带 token，Agent 从本地文件读取
```

## 平台检测

```bash
detect_platform() {
    OS=$(uname -s | tr '[:upper:]' '[:lower:]')
    ARCH=$(uname -m)

    # 架构名统一
    case $ARCH in
        x86_64|amd64)  ARCH="amd64" ;;
        aarch64|arm64) ARCH="arm64" ;;
        *)             echo "不支持的架构: $ARCH"; exit 1 ;;
    esac

    # 系统名统一
    case $OS in
        darwin) OS="darwin" ;;
        linux)  OS="linux" ;;
        *)      echo "不支持的系统: $OS"; exit 1 ;;
    esac

    echo "$OS/$ARCH"
}
```

## 下载逻辑

```bash
download_agent() {
    local PLATFORM=$(detect_platform)
    local DOWNLOAD_URL="${SERVER_URL}/api/long_cli/download?platform=${PLATFORM}"

    echo "正在下载 Agent (${PLATFORM})..."

    # 下载到临时文件，成功后再替换
    local TEMP_PATH="${INSTALL_DIR}/.armylong.tmp"
    curl -fsSL --connect-timeout 10 --max-time 300 "$DOWNLOAD_URL" -o "$TEMP_PATH"

    if [ $? -ne 0 ]; then
        echo "下载失败，5秒后重试..."
        rm -f "$TEMP_PATH"
        sleep 5
        return 1
    fi

    chmod +x "$TEMP_PATH"
    mv "$TEMP_PATH" "$BINARY_PATH"
    return 0
}
```

### 下载策略

- 先下载到临时文件，成功后再 `mv` 替换，避免下载中断导致二进制损坏
- 设置连接超时 10s，下载超时 300s
- 下载失败自动重试

## 版本检查

```bash
check_update() {
    # 本地没有二进制，需要下载
    if [ ! -f "$BINARY_PATH" ]; then
        return 0  # 需要下载
    fi

    # 查询远程最新版本
    local REMOTE_VERSION=$(curl -fsSL "${SERVER_URL}/api/long_cli/version" 2>/dev/null)

    # 查询本地版本
    local LOCAL_VERSION=$("$BINARY_PATH" version 2>/dev/null)

    if [ "$REMOTE_VERSION" != "$LOCAL_VERSION" ]; then
        echo "发现新版本: ${LOCAL_VERSION} → ${REMOTE_VERSION}"
        return 0  # 需要更新
    fi

    return 1  # 已是最新
}
```

## 主循环

```bash
main() {
    parse_args "$@"
    mkdir -p "$INSTALL_DIR"

    if [ ! -f "$BINARY_PATH" ] || check_update; then
        download_agent || { log "下载失败，退出"; exit 1; }
    fi

    # 构建 Agent 启动参数
    local AGENT_ARGS="agent --server=$SERVER_URL"
    if [ -n "$TOKEN" ]; then
        AGENT_ARGS="$AGENT_ARGS --token=$TOKEN"
    fi

    # 守护循环
    while true; do
        "$BINARY_PATH" $AGENT_ARGS
        EXIT_CODE=$?

        case $EXIT_CODE in
            0)
                echo "Agent 正常退出"
                break
                ;;
            42)
                echo "Agent 需要更新，正在下载新版本..."
                download_agent
                if [ $? -ne 0 ]; then
                    echo "更新下载失败，5秒后用旧版本重启..."
                    sleep 5
                fi
                # 更新后重启不带 --token，Agent 从本地文件读取
                AGENT_ARGS="agent --server=$SERVER_URL"
                continue
                ;;
            43)
                echo "Agent 需要重启..."
                continue
                ;;
            *)
                echo "Agent 异常退出 (code=$EXIT_CODE)，5秒后重试..."
                sleep 5
                continue
                ;;
        esac
    done
}
```

## 日志输出

所有输出带时间戳，方便排查问题：

```bash
log() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $1"
}
```

## 退出码约定

| Exit Code | 含义 | Bootstrap 行为 |
|-----------|------|----------------|
| 0 | 正常退出 | 退出循环，脚本结束 |
| 42 | 需要更新 | 下载新版本，重新启动 Agent（不带 --token，Agent 从本地文件读取） |
| 43 | 需要重启（不更新） | 直接重新启动 Agent |
| 其他 | 异常退出 | 等待 5s 后重新启动 Agent |

## 安全考虑

- Token 不出现在 URL 中，通过 `bash -s --` 参数传入
- 下载使用 HTTPS
- 先下载到临时文件，验证成功后再替换，防止二进制损坏
- Agent 二进制执行前确认有执行权限（`chmod +x`）
- 下载接口不需要 token 鉴权（二进制是公开的，token 只用于 WS 连接鉴权）

## 错误处理

| 场景 | 处理方式 |
|------|----------|
| 不支持的平台 | 直接退出，提示用户 |
| 下载失败 | 重试，5s 间隔 |
| 下载超时 | 300s 超时，失败后重试 |
| Agent 崩溃 | 5s 后自动重启 |
| 更新下载失败 | 用旧版本重启，不阻塞服务 |

## 完整脚本骨架

```bash
#!/bin/bash
set -euo pipefail

INSTALL_DIR="$HOME/.armylong"
BINARY_PATH="$INSTALL_DIR/armylong"
SERVER_URL=""
TOKEN=""

log() { echo "[$(date '+%Y-%m-%d %H:%M:%S')] $1"; }

parse_args() {
    while [[ $# -gt 0 ]]; do
        case $1 in
            --server=*)      SERVER_URL="${1#*=}"; shift ;;
            --token=*)       TOKEN="${1#*=}"; shift ;;
            --install-dir=*) INSTALL_DIR="${1#*=}"; shift ;;
            *) shift ;;
        esac
    done
}

detect_platform() { ... }
download_agent() { ... }
check_update() { ... }

main() {
    parse_args "$@"
    mkdir -p "$INSTALL_DIR"

    if [ ! -f "$BINARY_PATH" ] || check_update; then
        download_agent || { log "下载失败，退出"; exit 1; }
    fi

    # 构建 Agent 启动参数
    local AGENT_ARGS="agent --server=$SERVER_URL"
    if [ -n "$TOKEN" ]; then
        AGENT_ARGS="$AGENT_ARGS --token=$TOKEN"
    fi

    while true; do
        "$BINARY_PATH" $AGENT_ARGS
        EXIT_CODE=$?
        case $EXIT_CODE in
            0)  log "Agent 正常退出"; break ;;
            42) log "Agent 需要更新，正在下载..."; download_agent; AGENT_ARGS="agent --server=$SERVER_URL"; continue ;;
            43) log "Agent 需要重启"; continue ;;
            *)  log "Agent 异常退出 (code=$EXIT_CODE)，5秒后重试"; sleep 5; continue ;;
        esac
    done
}

main "$@"
```
