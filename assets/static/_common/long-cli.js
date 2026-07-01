import { Auth } from '/static/_common/auth.js';
import { showToast } from '/static/_common/ui.js';

// 龙的CLI - 公共组件
// 使用 xterm.js 实现真实终端体验
// WS双向通信：收Agent原始输出，发终端按键输入

const WS_PATH = '/ws/long_cli_web';
const RECONNECT_BASE_DELAY = 1000;
const RECONNECT_MAX_DELAY = 30000;
const HEARTBEAT_INTERVAL = 30000;

// Agent状态枚举
const STATUS = {
    ONLINE: 'online',
    OFFLINE: 'offline',
    UPDATING: 'updating'
};

class LongCli {
    constructor() {
        this._container = null;
        this._ws = null;
        this._status = STATUS.OFFLINE;
        this._agentInfo = null;
        this._reconnectAttempts = 0;
        this._reconnectTimer = null;
        this._heartbeatTimer = null;
        this._manualClose = false;
        this._term = null;
        this._fitAddon = null;
    }

    // ========== 生命周期 ==========

    // 初始化：渲染UI到容器，连接WS，查询状态
    init(container) {
        this._container = container;
        this._renderUI();
        this._initTerminal();
        this._connectWs();
        this._queryStatus();
    }

    // 销毁：断开WS，清理DOM
    destroy() {
        this._manualClose = true;
        this._clearReconnect();
        this._stopHeartbeat();
        if (this._ws) {
            this._ws.close();
            this._ws = null;
        }
        if (this._term) {
            this._term.dispose();
            this._term = null;
        }
        if (this._container) {
            this._container.innerHTML = '';
            this._container = null;
        }
    }

    // ========== xterm.js ==========

    _initTerminal() {
        const termContainer = this._container.querySelector('#cliTerminal');
        if (!termContainer) return;

        // 创建 xterm.js 终端实例
        this._term = new Terminal({
            cursorBlink: true,
            fontSize: 14,
            fontFamily: "'Menlo', 'Monaco', 'Courier New', monospace",
            theme: {
                background: '#1e1e2e',
                foreground: '#d4d4d4',
                cursor: '#d4d4d4',
                selectionBackground: '#3d3d5c',
                black: '#1e1e2e',
                red: '#f38ba8',
                green: '#a6e3a1',
                yellow: '#f9e2af',
                blue: '#89b4fa',
                magenta: '#cba6f7',
                cyan: '#94e2d5',
                white: '#d4d4d4',
                brightBlack: '#585b70',
                brightRed: '#f38ba8',
                brightGreen: '#a6e3a1',
                brightYellow: '#f9e2af',
                brightBlue: '#89b4fa',
                brightMagenta: '#cba6f7',
                brightCyan: '#94e2d5',
                brightWhite: '#e0e0e0'
            },
            allowProposedApi: true
        });

        // 加载 fit 插件（自适应容器大小）
        this._fitAddon = new FitAddon.FitAddon();
        this._term.loadAddon(this._fitAddon);

        // 打开终端
        this._term.open(termContainer);

        // 自适应大小
        this._fitAddon.fit();

        // 监听窗口大小变化
        this._resizeObserver = new ResizeObserver(() => {
            if (this._fitAddon) {
                this._fitAddon.fit();
                // 同步pty窗口大小
                if (this._term && this._status === STATUS.ONLINE) {
                    this._sendWs({ to: 'agent', type: 'long_cli_shell_resize', data: {
                        cols: this._term.cols,
                        rows: this._term.rows
                    } });
                }
            }
        });
        this._resizeObserver.observe(termContainer);

        // 监听终端输入（按键），通过WS发送给Agent
        this._term.onData((data) => {
            this._sendInput(data);
        });
    }

    // ========== WebSocket ==========

    _connectWs() {
        if (this._ws && (this._ws.readyState === WebSocket.CONNECTING || this._ws.readyState === WebSocket.OPEN)) {
            return;
        }

        const token = Auth.getToken();
        if (!token) return;

        this._manualClose = false;

        const protocol = location.protocol === 'https:' ? 'wss:' : 'ws:';
        const url = `${protocol}//${location.host}${WS_PATH}?token=${token}`;

        this._ws = new WebSocket(url);

        this._ws.onopen = () => {
            this._reconnectAttempts = 0;
            this._startHeartbeat();

            // WS连上时，如果Agent已在线，发空输入触发shell启动
            if (this._status === STATUS.ONLINE) {
                this._sendInput('');
            }
        };

        this._ws.onmessage = (event) => {
            try {
                const msg = JSON.parse(event.data);
                this._handleMessage(msg);
            } catch (e) {}
        };

        this._ws.onclose = () => {
            this._stopHeartbeat();
            if (!this._manualClose) {
                this._scheduleReconnect();
            }
        };

        this._ws.onerror = () => {
            if (this._ws) this._ws.close();
        };
    }

    _handleMessage(msg) {
        switch (msg.type) {
            case 'long_cli_status':
                this._onStatusMessage(msg.data);
                break;
            case 'long_cli_shell_output':
                this._onOutputMessage(msg.data);
                break;
            case 'long_cli_command_result':
                this._onResultMessage(msg.data);
                break;
        }
    }

    _onStatusMessage(data) {
        if (!data) return;
        this._agentInfo = data;
        this._setStatus(data.status || STATUS.OFFLINE);
    }

    _onOutputMessage(data) {
        if (!data || !this._term) return;
        const content = data.content || '';
        if (!content) return;

        // base64解码原始字节，写入xterm.js
        try {
            const binary = atob(content);
            const bytes = new Uint8Array(binary.length);
            for (let i = 0; i < binary.length; i++) {
                bytes[i] = binary.charCodeAt(i);
            }
            const decoder = new TextDecoder();
            const text = decoder.decode(bytes);
            this._term.write(text);
        } catch (e) {
            // 解码失败时直接写入原文
            this._term.write(content);
        }
    }

    _onResultMessage(data) {
        // 一次性命令模式的结果，在终端末尾显示退出码
        if (!data || !this._term) return;
        const exitCode = data.exit_code;
        this._term.write('\r\n\x1b[90m[退出码: ' + exitCode + ']\x1b[0m\r\n');
    }

    // ========== 心跳 & 重连 ==========

    _startHeartbeat() {
        this._stopHeartbeat();
        this._heartbeatTimer = setInterval(() => {
            this._sendWs({ to: 'server', type: 'ping', data: {} });
        }, HEARTBEAT_INTERVAL);
    }

    _stopHeartbeat() {
        if (this._heartbeatTimer) {
            clearInterval(this._heartbeatTimer);
            this._heartbeatTimer = null;
        }
    }

    _scheduleReconnect() {
        if (this._reconnectTimer) return;
        const delay = Math.min(
            RECONNECT_BASE_DELAY * Math.pow(2, this._reconnectAttempts),
            RECONNECT_MAX_DELAY
        );
        this._reconnectAttempts++;
        this._reconnectTimer = setTimeout(() => {
            this._reconnectTimer = null;
            this._connectWs();
        }, delay);
    }

    _clearReconnect() {
        if (this._reconnectTimer) {
            clearTimeout(this._reconnectTimer);
            this._reconnectTimer = null;
        }
        this._reconnectAttempts = 0;
    }

    // 发送WS消息，msg: { to, type, data }，from 自动填充为 'web'
    _sendWs(msg) {
        if (!this._ws || this._ws.readyState !== WebSocket.OPEN) return false;
        msg.from = 'web';
        this._ws.send(JSON.stringify(msg));
        return true;
    }

    // 发送终端按键输入给Agent
    _sendInput(input) {
        if (this._status !== STATUS.ONLINE) return;
        this._sendWs({ to: 'agent', type: 'long_cli_shell_input', data: { input: input } });
    }

    // ========== HTTP API ==========

    async _fetchApi(action, params = {}) {
        return Auth.fetchApi('/long_cli', action, params);
    }

    // 查询Agent状态
    async _queryStatus() {
        try {
            const result = await this._fetchApi('getAgentStatus', {});
            if (result.data.online) {
                this._agentInfo = result.data;
                this._setStatus(STATUS.ONLINE);
            } else {
                this._setStatus(STATUS.OFFLINE);
            }
        } catch (e) {}
    }

    // ========== 状态管理 ==========

    _setStatus(status) {
        this._status = status;
        this._updateStatusBar();

        // Agent上线时发空输入，触发shell启动，让prompt显示出来
        if (status === STATUS.ONLINE) {
            this._sendInput('');
        }
    }

    // ========== UI渲染 ==========

    _renderUI() {
        this._container.innerHTML =
            '<div class="cli-panel">' +
                '<div class="cli-status-bar">' +
                    '<span class="cli-status-dot" id="cliStatusDot"></span>' +
                    '<span class="cli-status-text" id="cliStatusText">离线</span>' +
                    '<span class="cli-agent-info" id="cliAgentInfo"></span>' +
                '</div>' +
                '<div class="cli-install-bar" id="cliInstallBar">' +
                    '<button class="cli-copy-btn" id="cliCopyBtn">复制</button>' +
                    '<label class="cli-autostart-label">' +
                        '<input type="checkbox" id="cliAutostartCheck" checked>' +
                        '<span>自启动</span>' +
                    '</label>' +
                    '<code class="cli-install-cmd" id="cliInstallCmd"></code>' +
                '</div>' +
                '<div class="cli-terminal" id="cliTerminal"></div>' +
            '</div>';

        this._setupInstallBar();
        this._updateStatusBar();
    }

    // 设置安装命令栏事件
    _setupInstallBar() {
        const checkbox = this._container.querySelector('#cliAutostartCheck');
        const copyBtn = this._container.querySelector('#cliCopyBtn');

        checkbox.addEventListener('change', () => this._updateInstallCmd());

        copyBtn.addEventListener('click', () => {
            const cmd = this._buildInstallCmd(false);
            const onCopied = () => {
                copyBtn.textContent = '已复制';
                copyBtn.classList.add('copied');
                setTimeout(() => {
                    copyBtn.textContent = '复制';
                    copyBtn.classList.remove('copied');
                }, 2000);
            };
            if (navigator.clipboard && navigator.clipboard.writeText) {
                navigator.clipboard.writeText(cmd).then(onCopied);
            } else {
                // HTTP 非安全上下文 fallback
                const ta = document.createElement('textarea');
                ta.value = cmd;
                ta.style.position = 'fixed';
                ta.style.opacity = '0';
                document.body.appendChild(ta);
                ta.select();
                document.execCommand('copy');
                document.body.removeChild(ta);
                onCopied();
            }
        });
    }

    // 构建安装命令，masked=true 显示***，masked=false 用真实token（用于复制）
    _buildInstallCmd(masked = true) {
        const token = Auth.getToken() || '';
        const displayToken = masked ? '***' : token;
        const checkbox = this._container.querySelector('#cliAutostartCheck');
        const autostart = checkbox ? checkbox.checked : true;
        const autostartArg = autostart ? ' --autostart' : '';
        const baseUrl = location.origin;
        const server = location.host;
        return `curl -fsSL ${baseUrl}/static/long-cli/_index/assets/shell/long-cli-bootstrap.sh | bash -s -- --server=${server} --cdn=${baseUrl}/static/long-cli/_index/assets/shell${autostartArg} --token=${displayToken}`;
    }

    // 更新安装命令显示
    _updateInstallCmd() {
        const cmdEl = this._container.querySelector('#cliInstallCmd');
        if (cmdEl) {
            cmdEl.textContent = this._buildInstallCmd(true);
        }
    }

    _updateStatusBar() {
        if (!this._container) return;

        const dot = this._container.querySelector('#cliStatusDot');
        const text = this._container.querySelector('#cliStatusText');
        const info = this._container.querySelector('#cliAgentInfo');
        const installBar = this._container.querySelector('#cliInstallBar');

        if (!dot) return;

        dot.className = 'cli-status-dot ' + this._status;

        switch (this._status) {
            case STATUS.ONLINE:
                text.textContent = '在线';
                info.textContent = (this._agentInfo?.os || '') + '/' + (this._agentInfo?.arch || '') + '  v' + (this._agentInfo?.version || '');
                if (installBar) installBar.style.display = 'none';
                break;
            case STATUS.OFFLINE:
                text.textContent = '离线 · 在系统终端中执行以下命令连接SHELL (允许查找本地网络中的设备)';
                info.textContent = '';
                if (installBar) {
                    installBar.style.display = 'flex';
                    this._updateInstallCmd();
                }
                break;
            case STATUS.UPDATING:
                text.textContent = '更新中';
                info.textContent = '';
                if (installBar) installBar.style.display = 'none';
                break;
        }
    }
}

// 全局单例
export const longCli = new LongCli();
