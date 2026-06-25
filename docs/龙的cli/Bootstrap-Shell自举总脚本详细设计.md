# Bootstrap Shell 自举总脚本详细设计

## 定位

Bootstrap Shell 是用户 `curl | bash` 下载执行的第一层脚本，负责检测平台、下载 Agent 二进制、注册系统自启服务、启动并守护 Agent 进程。

## 整体流程

### 用户手动执行（首次安装）

```
curl -fsSL https://xxx/long-cli-bootstrap.sh | bash -s -- --token=xxx
       │
       ▼
  解析参数（非 daemon 模式）
       │
       ▼
  检测平台 (OS + Arch)
       │
       ▼
  下载 Agent 二进制（首次）
       │
       ▼
  Token 持久化到本地文件
       │
       ▼
  --autostart 时：下载 Bootstrap + 注册自启 → 脚本退出，系统服务接管
  无 --autostart 时：直接进入守护循环
```

### 系统服务执行（daemon 模式）

```
Bootstrap（系统服务运行，带 --daemon 参数）
       │
       ▼
  跳过自启注册，从本地文件读取 Token
       │
       ▼
  启动 Agent（透传 -server 和 -token）
       │
       ▼
  监听退出码
       ├── 0  → 正常退出，脚本结束
       ├── 42 → 下载新版本，重新启动
       ├── 43 → 直接重新启动
       └── 其他 → 等待后重新启动
```

## 参数设计

通过 `bash -s --` 传入，避免在 URL 中暴露敏感信息。

| 参数 | 必填 | 说明 |
|------|------|------|
| --server= | 否 | 服务端地址，默认 `localhost` |
| --token= | 否 | 认证 Token，首次安装时由 Web 页面生成的命令带上；不传则从本地文件读取 |
| --daemon | 否 | 守护模式标记，系统服务启动时带此参数，跳过自启注册直接进入守护循环 |
| --autostart | 否 | 注册系统自启服务，默认不注册 |

示例：

```bash
# 不自启（默认）
curl -fsSL https://xxx/long-cli-bootstrap.sh | bash -s -- --token=abc123

# 自启
curl -fsSL https://xxx/long-cli-bootstrap.sh | bash -s -- --autostart --token=abc123

# 系统服务内部调用（用户无需手动执行）
/bin/bash ~/.long-cli/long-cli-bootstrap.sh --server=localhost --daemon
```

## 安装目录

```
~/.long-cli/
├── long-cli-bootstrap.sh   # Bootstrap 本地副本，系统服务执行这个
├── long-cli                # Agent 二进制
├── token                   # Token 持久化文件（权限 600）
└── long-cli.log            # 日志输出（系统服务运行时）
```

## Token 持久化

Bootstrap 收到 `--token` 时保存到 `~/.long-cli/token`（权限 600），启动 Agent 时从文件读取。

- 用户手动执行带 `--token` → 保存到本地文件
- 系统服务启动（无 `--token`）→ 从本地文件读取
- Token 过期后用户重新执行命令 → 覆盖本地文件

这样 plist/service 文件不需要存 token，token 更新只需重新执行安装命令。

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

    echo "$OS-$ARCH"
}
```

## 下载逻辑

### 下载 Agent

```bash
download_agent() {
    local PLATFORM=$(detect_platform)
    local DOWNLOAD_URL="${DOWNLOAD_BASE}/long-cli-${PLATFORM}"
    local TEMP_PATH="${INSTALL_DIR}/.long-cli.tmp"

    log "正在下载 Agent (${PLATFORM})..."
    curl -fsSL --connect-timeout 10 --max-time 300 "$DOWNLOAD_URL" -o "$TEMP_PATH" || {
        rm -f "$TEMP_PATH"
        return 1
    }

    chmod +x "$TEMP_PATH"
    mv "$TEMP_PATH" "$BINARY_PATH"
    log "下载完成"
}
```

### 下载 Bootstrap 自身

`curl | bash` 管道模式下脚本在内存中运行，没有落盘。系统服务需要引用本地文件，因此 Bootstrap 启动时从同一 URL 下载自身到本地：

```bash
download_bootstrap() {
    local DOWNLOAD_URL="${DOWNLOAD_BASE}/long-cli-bootstrap.sh"
    log "正在下载 Bootstrap..."
    curl -fsSL --connect-timeout 10 --max-time 60 "$DOWNLOAD_URL" -o "$BOOTSTRAP_PATH" || {
        rm -f "$BOOTSTRAP_PATH"
        return 1
    }
    chmod +x "$BOOTSTRAP_PATH"
    log "Bootstrap 下载完成"
}
```

### 下载策略

- 先下载到临时文件，成功后再 `mv` 替换，避免下载中断导致二进制损坏
- 设置连接超时 10s，下载超时 300s
- 下载失败自动重试

## 系统自启服务

Bootstrap 注册系统自启服务后，当前脚本退出，由系统服务接管守护循环。避免双实例互相踢连接。

**自启注册失败时，脚本不会退出，而是继续运行守护循环作为兜底**，用户也可以手动执行命令。

### macOS: launchd

用户级 LaunchAgent，不需要 sudo，不会被系统拦截。

```bash
setup_launchd() {
    local PLIST_PATH="$HOME/Library/LaunchAgents/com.long-cli.plist"
    local BINARY_ABS=$(cd "$INSTALL_DIR" && pwd)/long-cli-bootstrap.sh

    cat > "$PLIST_PATH" << EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.long-cli</string>
    <key>ProgramArguments</key>
    <array>
        <string>/bin/bash</string>
        <string>${BINARY_ABS}</string>
        <string>--server=${WS_SERVER}</string>
        <string>--daemon</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>
    <key>EnvironmentVariables</key>
    <dict>
        <key>HOME</key>
        <string>${HOME}</string>
        <key>PATH</key>
        <string>/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin</string>
        <key>LANG</key>
        <string>en_US.UTF-8</string>
        <key>TERM</key>
        <string>xterm-256color</string>
    </dict>
    <key>WorkingDirectory</key>
    <string>${HOME}</string>
    <key>StandardOutPath</key>
    <string>${INSTALL_DIR}/long-cli.log</string>
    <key>StandardErrorPath</key>
    <string>${INSTALL_DIR}/long-cli.log</string>
</dict>
</plist>
EOF

    launchctl unload "$PLIST_PATH" 2>/dev/null || true
    launchctl load "$PLIST_PATH"
}
```

| 配置项 | 说明 |
|--------|------|
| --daemon | 系统服务启动时带此参数，跳过自启注册 |
| RunAtLoad | 注册后立即启动，开机自启 |
| KeepAlive | Agent 退出后自动重启 |
| EnvironmentVariables | 设置 HOME、PATH、LANG、TERM，确保 shell 正常运行 |
| WorkingDirectory | 工作目录设为用户 home |
| StandardOutPath/StandardErrorPath | 日志输出到文件 |

macOS Ventura 之后，新增 LaunchAgent 会出现在 **系统设置 → 通用 → 登录项与扩展**，用户可以看到并手动关闭。

### Linux: systemd

用户级服务，不需要 sudo。

```bash
setup_systemd() {
    local SYSTEMD_DIR="$HOME/.config/systemd/user"
    local SERVICE_PATH="${SYSTEMD_DIR}/com.long-cli.service"
    local BINARY_ABS=$(cd "$INSTALL_DIR" && pwd)/long-cli-bootstrap.sh

    mkdir -p "$SYSTEMD_DIR"

    cat > "$SERVICE_PATH" << EOF
[Unit]
Description=龙的CLI Agent

[Service]
ExecStart=/bin/bash ${BINARY_ABS} --server=${WS_SERVER} --daemon
Environment=HOME=${HOME}
Environment=PATH=/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin
Environment=LANG=en_US.UTF-8
Environment=TERM=xterm-256color
WorkingDirectory=${HOME}
Restart=always
RestartSec=5
StandardOutput=file:${INSTALL_DIR}/long-cli.log
StandardError=file:${INSTALL_DIR}/long-cli.log

[Install]
WantedBy=default.target
EOF

    systemctl --user daemon-reload
    systemctl --user enable com.long-cli.service
    systemctl --user start com.long-cli.service
}
```

| 配置项 | 说明 |
|--------|------|
| --daemon | 系统服务启动时带此参数，跳过自启注册 |
| Environment | 设置 HOME、PATH、LANG、TERM |
| WorkingDirectory | 工作目录设为用户 home |
| Restart=always | Agent 退出后自动重启 |
| RestartSec=5 | 重启间隔 5 秒 |
| StandardOutput/StandardError=file: | 覆盖写日志（每次服务启动清空） |
| WantedBy=default.target | 开机自启 |

## 主循环

```bash
main() {
    parse_args "$@"
    mkdir -p "$INSTALL_DIR"

    # 首次下载 Agent
    if [ ! -f "$BINARY_PATH" ]; then
        download_agent || { log "下载失败，退出"; exit 1; }
    fi

    # Token 持久化：传入 --token 时保存到本地文件，启动 Agent 时从文件读取
    local TOKEN_PATH="$INSTALL_DIR/token"
    if [ -n "$TOKEN" ]; then
        echo -n "$TOKEN" > "$TOKEN_PATH"
        chmod 600 "$TOKEN_PATH"
    fi
    if [ -z "$TOKEN" ] && [ -f "$TOKEN_PATH" ]; then
        TOKEN=$(cat "$TOKEN_PATH")
    fi

    # 首次安装且启用自启：下载 Bootstrap + 注册自启（成功则退出，由系统服务接管；失败则继续守护循环作为兜底）
    # daemon 模式（系统服务启动）或无 --autostart：跳过自启注册，直接进入守护循环
    if [ "$DAEMON_MODE" = false ] && [ "$AUTOSTART" = true ]; then
        if [ ! -f "$BOOTSTRAP_PATH" ]; then
            download_bootstrap || log "Bootstrap 下载失败，跳过自启注册"
        fi

        if [ -f "$BOOTSTRAP_PATH" ]; then
            if setup_autostart; then
                log "自启服务已启动，当前脚本退出"
                exit 0
            else
                log "自启注册失败，以守护模式运行（用户可手动执行命令作为兜底）"
            fi
        fi
    fi

    # 构建 Agent 参数
    local AGENT_ARGS="-server=${WS_SERVER}"
    [ -n "$TOKEN" ] && AGENT_ARGS="${AGENT_ARGS} -token=${TOKEN}"

    # 守护循环
    local UPDATE_RETRIES=0
    while true; do
        local EXIT_CODE=0
        "$BINARY_PATH" $AGENT_ARGS || EXIT_CODE=$?
        case $EXIT_CODE in
            0)  log "Agent 正常退出"; break ;;
            42) UPDATE_RETRIES=$((UPDATE_RETRIES + 1))
                if [ $UPDATE_RETRIES -ge 3 ]; then
                    log "连续3次更新后仍需更新，新版本可能尚未部署，1分钟后重试"
                    sleep 60
                    UPDATE_RETRIES=0
                fi
                log "Agent 需要更新，正在下载新版本..."
                download_agent || log "下载失败，用旧版本重启"
                continue ;;
            43) log "Agent 需要重启"; continue ;;
            *)  log "Agent 异常退出 (code=${EXIT_CODE})，5秒后重试"; sleep 5; continue ;;
        esac
    done
}
```

## 退出码约定

| Exit Code | 含义 | Bootstrap 行为 |
|-----------|------|----------------|
| 0 | 正常退出 | 退出循环，脚本结束 |
| 42 | 需要更新 | 下载新版本，重新启动 Agent |
| 43 | 需要重启（不更新） | 直接重新启动 Agent |
| 其他 | 异常退出 | 等待 5s 后重新启动 Agent |

## 更新死循环保护

如果服务端推送了更新但新版本二进制尚未部署，Agent 会反复 exit 42 导致死循环。Bootstrap 加入重试计数：

- 连续 3 次 exit 42 后，等待 60 秒再重试
- 正常部署新版本后，Agent 版本号变化，不会触发此保护

## 日志输出

所有输出带时间戳，方便排查问题：

```bash
log() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $1"
}
```

- 用户手动执行时，日志输出到终端
- 系统服务运行时，日志输出到 `~/.long-cli/long-cli.log`（覆盖写，每次服务启动清空）

## 安全考虑

- Token 不出现在 URL 中，通过 `bash -s --` 参数传入
- Token 持久化文件权限 600，仅用户可读写
- 下载使用 HTTPS
- 先下载到临时文件，验证成功后再替换，防止二进制损坏
- Agent 二进制执行前确认有执行权限（`chmod +x`）
- 下载接口不需要 token 鉴权（二进制是公开的，token 只用于 WS 连接鉴权）
- macOS LaunchAgent 放在用户级目录（`~/Library/LaunchAgents`），不需要 sudo

## 错误处理

| 场景 | 处理方式 |
|------|----------|
| 不支持的平台 | 直接退出，提示用户 |
| 下载失败 | 重试，5s 间隔 |
| 下载超时 | 300s 超时，失败后重试 |
| Agent 崩溃 | 5s 后自动重启 |
| 更新下载失败 | 用旧版本重启，不阻塞服务 |
| 连续更新失败 | 3 次后等待 60s，避免死循环 |
| Bootstrap 下载失败 | 跳过自启注册，直接运行守护循环 |
| 自启注册失败 | 继续运行守护循环作为兜底，用户也可手动执行命令 |

## 完整脚本骨架

```bash
#!/bin/bash
set -euo pipefail

# ========== 配置（按需修改） ==========
DOWNLOAD_BASE="http://localhost/static/long-cli/_index/assets/shell"
WS_SERVER="localhost"
# ======================================

INSTALL_DIR="$HOME/.long-cli"
BINARY_PATH="$INSTALL_DIR/long-cli"
BOOTSTRAP_PATH="$INSTALL_DIR/long-cli-bootstrap.sh"
TOKEN=""
DAEMON_MODE=false
AUTOSTART=false
SERVICE_ID="com.long-cli"

log() { echo "[$(date '+%Y-%m-%d %H:%M:%S')] $1"; }

parse_args() {
    while [[ $# -gt 0 ]]; do
        case $1 in
            --server=*)    WS_SERVER="${1#*=}"; shift ;;
            --token=*)     TOKEN="${1#*=}"; shift ;;
            --daemon)      DAEMON_MODE=true; shift ;;
            --autostart)   AUTOSTART=true; shift ;;
            *) shift ;;
        esac
    done
}

detect_platform() { ... }
download_agent() { ... }
download_bootstrap() { ... }
setup_launchd() { ... }
setup_systemd() { ... }
setup_autostart() { ... }

main() {
    parse_args "$@"
    mkdir -p "$INSTALL_DIR"

    # 首次下载 Agent
    if [ ! -f "$BINARY_PATH" ]; then
        download_agent || { log "下载失败，退出"; exit 1; }
    fi

    # Token 持久化
    local TOKEN_PATH="$INSTALL_DIR/token"
    if [ -n "$TOKEN" ]; then
        echo -n "$TOKEN" > "$TOKEN_PATH"
        chmod 600 "$TOKEN_PATH"
    fi
    if [ -z "$TOKEN" ] && [ -f "$TOKEN_PATH" ]; then
        TOKEN=$(cat "$TOKEN_PATH")
    fi

    # 首次安装且启用自启：下载 Bootstrap + 注册自启
    # daemon 模式或无 --autostart：跳过自启注册
    if [ "$DAEMON_MODE" = false ] && [ "$AUTOSTART" = true ]; then
        if [ ! -f "$BOOTSTRAP_PATH" ]; then
            download_bootstrap || log "Bootstrap 下载失败，跳过自启注册"
        fi

        if [ -f "$BOOTSTRAP_PATH" ]; then
            if setup_autostart; then
                log "自启服务已启动，当前脚本退出"
                exit 0
            else
                log "自启注册失败，以守护模式运行"
            fi
        fi
    fi

    # 构建 Agent 参数
    local AGENT_ARGS="-server=${WS_SERVER}"
    [ -n "$TOKEN" ] && AGENT_ARGS="${AGENT_ARGS} -token=${TOKEN}"

    # 守护循环
    local UPDATE_RETRIES=0
    while true; do
        local EXIT_CODE=0
        "$BINARY_PATH" $AGENT_ARGS || EXIT_CODE=$?
        case $EXIT_CODE in
            0)  log "Agent 正常退出"; break ;;
            42) UPDATE_RETRIES=$((UPDATE_RETRIES + 1))
                if [ $UPDATE_RETRIES -ge 3 ]; then
                    log "连续3次更新后仍需更新，1分钟后重试"
                    sleep 60
                    UPDATE_RETRIES=0
                fi
                log "Agent 需要更新，正在下载..."
                download_agent || log "下载失败，用旧版本重启"
                continue ;;
            43) log "Agent 需要重启"; continue ;;
            *)  log "Agent 异常退出 (code=$EXIT_CODE)，5秒后重试"; sleep 5; continue ;;
        esac
    done
}

main "$@"
```
