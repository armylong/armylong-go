# Bootstrap Shell 自举总脚本详细设计

## 定位

Bootstrap Shell 是用户 `curl | bash` 下载执行的第一层脚本，负责检测平台、下载 Agent 二进制、注册系统自启服务、启动并守护 Agent 进程。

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
  下载 Agent 二进制（首次）
       │
       ▼
  下载 Bootstrap 自身到本地（首次）
       │
       ▼
  注册系统自启服务
       │
       ▼
  当前脚本退出，系统服务接管
```

系统服务启动后的守护循环：

```
Bootstrap（系统服务运行）
       │
       ▼
  启动 Agent（透传 -server）
       │
       ▼
  监听退出码
       ├── 0  → 正常退出，脚本结束
       ├── 42 → 下载新版本，重新启动（不带 -token，Agent 从本地文件读取）
       ├── 43 → 直接重新启动
       └── 其他 → 等待后重新启动
```

## 参数设计

通过 `bash -s --` 传入，避免在 URL 中暴露敏感信息。

| 参数 | 必填 | 说明 |
|------|------|------|
| --server | 是 | 服务端地址，如 `wss://xxx.com`（Bootstrap Shell 参数用双横线） |
| --token | 否 | 认证 Token，首次安装时由 Web 页面生成的命令带上；不传则 Agent 从本地文件读取或走浏览器授权 |

示例：

```bash
# 首次安装：Web 页面生成的命令，带 token
curl -fsSL https://xxx/api/bootstrap | bash -s -- --server=wss://xxx.com --token=abc123

# 后续 Bootstrap 重启 Agent 时不带 token，Agent 从本地文件读取
```

## 安装目录

```
~/.long-cli/
├── long-cli-bootstrap.sh   # Bootstrap 本地副本，系统服务执行这个
├── long-cli                # Agent 二进制
├── token                   # Token 持久化（Agent 管理）
└── agent.log               # 日志输出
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
    local PLIST_PATH="$HOME/Library/LaunchAgents/com.armylong.long-cli.plist"
    local BINARY_ABS=$(cd "$INSTALL_DIR" && pwd)/long-cli-bootstrap.sh

    cat > "$PLIST_PATH" << EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.armylong.long-cli</string>
    <key>ProgramArguments</key>
    <array>
        <string>/bin/bash</string>
        <string>${BINARY_ABS}</string>
        <string>--server=${WS_SERVER}</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>
    <key>StandardOutPath</key>
    <string>${INSTALL_DIR}/agent.log</string>
    <key>StandardErrorPath</key>
    <string>${INSTALL_DIR}/agent.log</string>
</dict>
</plist>
EOF

    launchctl unload "$PLIST_PATH" 2>/dev/null || true
    launchctl load "$PLIST_PATH"
}
```

| 配置项 | 说明 |
|--------|------|
| RunAtLoad | 注册后立即启动，开机自启 |
| KeepAlive | Agent 退出后自动重启（替代 Bootstrap 守护循环） |
| StandardOutPath/StandardErrorPath | 日志输出到文件 |

macOS Ventura 之后，新增 LaunchAgent 会出现在 **系统设置 → 通用 → 登录项与扩展**，用户可以看到并手动关闭。

### Linux: systemd

用户级服务，不需要 sudo。

```bash
setup_systemd() {
    local SYSTEMD_DIR="$HOME/.config/systemd/user"
    local SERVICE_PATH="${SYSTEMD_DIR}/com.armylong.long-cli.service"
    local BINARY_ABS=$(cd "$INSTALL_DIR" && pwd)/long-cli-bootstrap.sh

    mkdir -p "$SYSTEMD_DIR"

    cat > "$SERVICE_PATH" << EOF
[Unit]
Description=龙的CLI Agent

[Service]
ExecStart=/bin/bash ${BINARY_ABS} --server=${WS_SERVER}
Restart=always
RestartSec=5
StandardOutput=append:${INSTALL_DIR}/agent.log
StandardError=append:${INSTALL_DIR}/agent.log

[Install]
WantedBy=default.target
EOF

    systemctl --user daemon-reload
    systemctl --user enable com.armylong.long-cli.service
    systemctl --user start com.armylong.long-cli.service
}
```

| 配置项 | 说明 |
|--------|------|
| Restart=always | Agent 退出后自动重启 |
| RestartSec=5 | 重启间隔 5 秒 |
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

    # 下载 Bootstrap 自身到本地（系统服务需要引用本地文件）
    if [ ! -f "$BOOTSTRAP_PATH" ]; then
        download_bootstrap || log "Bootstrap 下载失败，跳过自启注册"
    fi

    # 注册系统自启服务（成功则退出，由系统服务接管；失败则继续守护循环作为兜底）
    if [ -f "$BOOTSTRAP_PATH" ]; then
        if setup_autostart; then
            log "自启服务已启动，当前脚本退出"
            exit 0
        else
            log "自启注册失败，以守护模式运行（用户可手动执行命令作为兜底）"
        fi
    fi

    # 构建 Agent 参数
    local AGENT_ARGS="-server=${WS_SERVER}"
    [ -n "$TOKEN" ] && AGENT_ARGS="${AGENT_ARGS} -token=${TOKEN}"

    # 守护循环（系统服务运行时走这里）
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
| 42 | 需要更新 | 下载新版本，重新启动 Agent（不带 -token，Agent 从本地文件读取） |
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

系统服务运行时，日志输出到 `~/.long-cli/agent.log`。

## 安全考虑

- Token 不出现在 URL 中，通过 `bash -s --` 参数传入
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
SERVICE_ID="com.armylong.long-cli"

log() { echo "[$(date '+%Y-%m-%d %H:%M:%S')] $1"; }

parse_args() { ... }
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

    # 下载 Bootstrap 自身到本地
    if [ ! -f "$BOOTSTRAP_PATH" ]; then
        download_bootstrap || log "Bootstrap 下载失败，跳过自启注册"
    fi

    # 注册系统自启服务（成功则退出，由系统服务接管；失败则继续守护循环作为兜底）
    if [ -f "$BOOTSTRAP_PATH" ]; then
        if setup_autostart; then
            log "自启服务已启动，当前脚本退出"
            exit 0
        else
            log "自启注册失败，以守护模式运行"
        fi
    fi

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
