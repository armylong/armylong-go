#!/bin/bash
set -euo pipefail

# ========== 由命令行参数server指定服务器地址 默认localhost ==========
SERVER=""
# ======================================SERVER="localhost"
CDN_BASE=""

INSTALL_DIR="$HOME/.armylong/long-cli"
CONFIG_PATH="$INSTALL_DIR/.config"
BINARY_PATH="$INSTALL_DIR/long-cli"
BOOTSTRAP_FILENAME="long-cli-bootstrap.sh"
BOOTSTRAP_PATH="$INSTALL_DIR/$BOOTSTRAP_FILENAME"
PID_FILE="$INSTALL_DIR/.bootstrap.pid"
TOKEN_PATH="$INSTALL_DIR/.token"
TOKEN=""
DAEMON_MODE=false
AUTOSTART=false
SERVICE_ID="com.long-cli"
PLIST_PATH=""


log() { echo "[$(date '+%Y-%m-%d %H:%M:%S')] [bootstrap] $1"; }

parse_args() {
    # 1. 从 .config 加载已有配置（如果文件存在）
    if [ -f "$CONFIG_PATH" ]; then
        source "$CONFIG_PATH"
    fi

    # 2. 解析命令行参数，覆盖已有配置
    while [[ $# -gt 0 ]]; do
        case $1 in
            --server=*)    SERVER="${1#*=}"; shift ;;
            --cdn=*)       CDN_BASE="${1#*=}"; shift ;;
            --token=*)     TOKEN="${1#*=}"; shift ;;
            --daemon)      DAEMON_MODE=true; shift ;;
            --autostart)   AUTOSTART=true; shift ;;
            *) shift ;;
        esac
    done

    # 3. 默认值处理
    [ -z "$SERVER" ] && SERVER="localhost"
    [ -z "$CDN_BASE" ] && CDN_BASE="http://${SERVER}/static/long-cli/_index/assets/shell"
    [ -z "$TOKEN" ] && { log "配置缺少 TOKEN"; exit 1; }

    # 4. 写回 .config
    cat > "$CONFIG_PATH" << EOF
TOKEN=${TOKEN}
SERVER=${SERVER}
CDN_BASE=${CDN_BASE}
EOF
    chmod 600 "$CONFIG_PATH"

    # 5. 设置下载地址
    DOWNLOAD_BASE="$CDN_BASE"
}


detect_platform() {
    local OS=$(uname -s | tr '[:upper:]' '[:lower:]')
    local ARCH=$(uname -m)

    case $ARCH in
        x86_64|amd64)  ARCH="amd64" ;;
        aarch64|arm64) ARCH="arm64" ;;
        *) log "不支持的架构: $ARCH"; exit 1 ;;
    esac

    case $OS in
        darwin|linux) ;;
        *) log "不支持的系统: $OS"; exit 1 ;;
    esac

    echo "${OS}-${ARCH}"
}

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

# 下载 Bootstrap 到指定路径（默认 BOOTSTRAP_PATH）
download_bootstrap() {
    local OUTPUT_PATH="${1:-$BOOTSTRAP_PATH}"
    local DOWNLOAD_URL="${DOWNLOAD_BASE}/$BOOTSTRAP_FILENAME"
    log "正在下载 Bootstrap..."
    curl -fsSL --connect-timeout 10 --max-time 60 "$DOWNLOAD_URL" -o "$OUTPUT_PATH" || {
        rm -f "$OUTPUT_PATH"
        return 1
    }
    chmod +x "$OUTPUT_PATH"
    log "Bootstrap 下载完成"
}

# 注册 macOS launchd 自启服务，成功返回0，失败返回1
setup_launchd() {
    PLIST_PATH="$HOME/Library/LaunchAgents/${SERVICE_ID}.plist"
    local BINARY_ABS=$(cd "$INSTALL_DIR" && pwd)/$BOOTSTRAP_FILENAME

    cat > "$PLIST_PATH" << EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>${SERVICE_ID}</string>
    <key>ProgramArguments</key>
    <array>
        <string>/bin/bash</string>
        <string>${BINARY_ABS}</string>
        <string>agent</string>
        <string>--server=${WS_SERVER}</string>
        <string>--cdn=${CDN_BASE}</string>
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
        <key>SHELL</key>
        <string>${SHELL}</string>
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

    # 卸载旧服务（如果存在）
    launchctl unload "$PLIST_PATH" 2>/dev/null || true
    sleep 1 # 等待服务卸载完成防止ws连接顺序混乱
    # 加载新服务
    if launchctl load "$PLIST_PATH" 2>/dev/null; then
        log "macOS 自启服务已注册"
        return 0
    else
        log "macOS 自启服务注册失败"
        rm -f "$PLIST_PATH"
        return 1
    fi
}

# 注册 Linux systemd 用户级自启服务，成功返回0，失败返回1
setup_systemd() {
    local SYSTEMD_DIR="$HOME/.config/systemd/user"
    local SERVICE_PATH="${SYSTEMD_DIR}/${SERVICE_ID}.service"
    local BINARY_ABS=$(cd "$INSTALL_DIR" && pwd)/$BOOTSTRAP_FILENAME

    mkdir -p "$SYSTEMD_DIR"

    cat > "$SERVICE_PATH" << EOF
[Unit]
Description=龙的CLI Agent

[Service]
ExecStart=/bin/bash ${BINARY_ABS} agent --server=${WS_SERVER} --cdn=${CDN_BASE} --daemon
Environment=HOME=${HOME}
Environment=PATH=/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin
Environment=LANG=en_US.UTF-8
Environment=TERM=xterm-256color
Environment=SHELL=${SHELL}
WorkingDirectory=${HOME}
Restart=always
RestartSec=5
StandardOutput=file:${INSTALL_DIR}/long-cli.log
StandardError=file:${INSTALL_DIR}/long-cli.log

[Install]
WantedBy=default.target
EOF

    if systemctl --user daemon-reload 2>/dev/null \
        && systemctl --user enable "${SERVICE_ID}.service" 2>/dev/null \
        && systemctl --user start "${SERVICE_ID}.service" 2>/dev/null; then
        log "Linux 自启服务已注册"
        # 开启 linger，确保用户退出登录后服务不中断
        loginctl enable-linger 2>/dev/null && log "用户 linger 已开启" || true
        return 0
    else
        log "Linux 自启服务注册失败"
        rm -f "$SERVICE_PATH"
        return 1
    fi
}

# 注册 long-cli 到 PATH：优先软链，失败则追加到 shell profile
setup_path() {
    # 优先尝试软链到 /usr/local/bin
    if ln -sf "$BINARY_PATH" /usr/local/bin/long-cli 2>/dev/null; then
        log "已创建软链 /usr/local/bin/long-cli"
        return
    fi

    # 软链失败，追加到 shell profile
    local PROFILE=""
    case $SHELL in
        */zsh)  PROFILE="$HOME/.zshrc" ;;
        */bash) PROFILE="$HOME/.bashrc" ;;
        *)      PROFILE="$HOME/.profile" ;;
    esac

    # 检查是否已存在，避免重复追加
    if ! grep -q "$INSTALL_DIR" "$PROFILE" 2>/dev/null; then
        echo '' >> "$PROFILE"
        echo '# long-cli' >> "$PROFILE"
        echo "export PATH=\"${INSTALL_DIR}:\$PATH\"" >> "$PROFILE"
        log "已追加 PATH 到 ${PROFILE}（新终端生效）"
    fi
}

# 取消注册 long-cli 到 PATH
unsetup_path() {
    # 移除软链
    rm -f /usr/local/bin/long-cli
    rm -f /usr/local/bin/long-cli-bootstrap
}

# 注册系统自启服务
setup_autostart() {
    local OS=$(uname -s | tr '[:upper:]' '[:lower:]')
    case $OS in
        darwin) setup_launchd ;;
        linux)  setup_systemd ;;
    esac
}

uninstall_launchd() {
    launchctl unload "$PLIST_PATH" 2>/dev/null || true
}

uninstall_systemd() {
    systemctl --user disable "${SERVICE_ID}.service" 2>/dev/null || true
    systemctl --user stop "${SERVICE_ID}.service" 2>/dev/null || true
}

# 卸载系统服务
uninstall_autostart() {
	rm -rf "$INSTALL_DIR"
	# 取消注册 long-cli 到 PATH
    unsetup_path

	log "卸载完成"

	# 卸载系统自启服务
    local OS=$(uname -s | tr '[:upper:]' '[:lower:]')
    case $OS in
        darwin) uninstall_launchd ;;
        linux)  uninstall_systemd ;;
    esac
}

main() {
    parse_args "$@"
    mkdir -p "$INSTALL_DIR"

    # 首次下载 Agent
    download_agent || { log "下载失败，退出"; exit 1; }

    # 注册 long-cli 到 PATH：优先软链，失败则追加到 shell profile
    setup_path

    # Token 持久化：传入 --token 时保存到本地文件，启动 Agent 时从文件读取
    if [ -n "$TOKEN" ]; then
        echo -n "$TOKEN" > "$TOKEN_PATH"
        chmod 600 "$TOKEN_PATH"
    fi
    if [ -z "$TOKEN" ] && [ -f "$TOKEN_PATH" ]; then
        TOKEN=$(cat "$TOKEN_PATH")
    fi

	# 手动模式
    if [ "$DAEMON_MODE" = false ]; then
        if [ "$AUTOSTART" = true ]; then
            # 配置自启
	        download_bootstrap || log "Bootstrap 下载失败，跳过自启注册"
	
	        if [ -f "$BOOTSTRAP_PATH" ]; then
	            if setup_autostart; then
	                log "自启服务已启动，当前脚本退出"
	                exit 0
	            else
	                log "自启注册失败，手动模式运行"
	            fi
	        fi
        else
            # 不配置自启
            # 防止影响系统服务：检测 PID 文件，已有实例在运行则退出
            if [ -f "$PID_FILE" ]; then
                OLD_PID=$(cat "$PID_FILE")
                if kill -0 "$OLD_PID" 2>/dev/null; then
                    log "已有实例运行 (PID=$OLD_PID)，不允许多实例运行"
                    exit 0
                fi
            fi
            log "手动模式运行"
        fi
	else
		echo $$ > "$PID_FILE"
        log "守护模式运行"
    fi

    # 构建 Agent 参数
    local AGENT_ARGS="agent -server=${SERVER}"
    [ -n "$TOKEN" ] && AGENT_ARGS="${AGENT_ARGS} -token=${TOKEN}"

    # 守护循环
    local UPDATE_RETRIES=0
    local AGENT_START_TIME=0
    while true; do
        AGENT_START_TIME=$(date +%s)
        local EXIT_CODE=0
        "$BINARY_PATH" $AGENT_ARGS || EXIT_CODE=$?
        case $EXIT_CODE in
            0)  log "Agent 正常退出"; break ;;
            42) # 运行超过30秒说明上次更新已成功，重置计数器
                if [ $(($(date +%s) - AGENT_START_TIME)) -gt 30 ]; then
                    UPDATE_RETRIES=0
                fi
                UPDATE_RETRIES=$((UPDATE_RETRIES + 1))
                if [ $UPDATE_RETRIES -ge 3 ]; then
                    log "连续3次更新后仍需更新，新版本可能尚未部署，1分钟后重试"
                    sleep 60
                    UPDATE_RETRIES=0
                fi
                log "Agent 需要更新，正在下载新版本..."
                download_agent || log "下载失败，用旧版本重启"
                # daemon 模式下检查 bootstrap 是否也需要更新
                if [ -f "$BOOTSTRAP_PATH" ] && [ "$DAEMON_MODE" = true ]; then
                    local TEMP_BOOTSTRAP="${INSTALL_DIR}/.bootstrap.tmp"
                    if download_bootstrap "$TEMP_BOOTSTRAP"; then
                        if ! diff -q "$TEMP_BOOTSTRAP" "$BOOTSTRAP_PATH" > /dev/null 2>&1; then
                            mv "$TEMP_BOOTSTRAP" "$BOOTSTRAP_PATH"
                            log "Bootstrap 已更新，服务已重启..."
                            exit 0
                        else
                            rm -f "$TEMP_BOOTSTRAP"
                            log "Bootstrap 无变化，无需重启服务"
                        fi
                    else
                        rm -f "$TEMP_BOOTSTRAP"
                    fi
                fi
                continue ;;
            43) log "Agent 需要重启"; continue ;;
            99) uninstall_autostart; break ;;
            *)  log "Agent 异常退出 (code=${EXIT_CODE})，5秒后重试"; sleep 5; continue ;;
        esac
    done
}

main "$@"
