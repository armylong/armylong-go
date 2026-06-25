import { Auth } from '/static/_common/auth.js';
import { showToast } from '/static/_common/ui.js';

// 龙的CLI - 公共组件
// 可被任何页面嵌入，也可作为独立页面使用
// 自管理WS连接，不依赖全局ws单例，避免与其他WS连接冲突

const API_BASE = '/long_cli';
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
        this._pendingCommands = new Map();
        this._commandHistory = [];
        this._historyIndex = -1;
        this._reconnectAttempts = 0;
        this._reconnectTimer = null;
        this._heartbeatTimer = null;
        this._manualClose = false;
        this._outputEl = null;
        this._inputEl = null;
    }

    // ========== 生命周期 ==========

    // 初始化：渲染UI到容器，连接WS，查询状态
    init(container) {
        this._container = container;
        this._renderUI();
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
        if (this._container) {
            this._container.innerHTML = '';
            this._container = null;
        }
        this._outputEl = null;
        this._inputEl = null;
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
            case 'long_cli_output':
                this._onOutputMessage(msg.data);
                break;
            case 'long_cli_result':
                this._onResultMessage(msg.data);
                break;
        }
    }

    _onStatusMessage(data) {
        if (!data) return;
        this._agentInfo = data;
        this._setStatus(data.status || STATUS.OFFLINE);

        if (data.status === STATUS.ONLINE) {
            this._appendSystemLine('Agent已上线 ' + (data.os || '') + '/' + (data.arch || '') + ' v' + (data.version || ''));
        } else if (data.status === STATUS.OFFLINE) {
            this._appendSystemLine('Agent已离线');
        } else if (data.status === STATUS.UPDATING) {
            this._appendSystemLine('Agent正在更新...');
        }
    }

    _onOutputMessage(data) {
        if (!data) return;
        const content = data.content || '';
        if (content) {
            this._appendOutputLine(content);
        }
    }

    _onResultMessage(data) {
        if (!data) return;
        const exitCode = data.exit_code;
        const output = data.output || '';

        if (output) {
            this._appendOutputLine(output);
        }

        // 标记命令完成
        if (data.msg_id && this._pendingCommands.has(data.msg_id)) {
            this._pendingCommands.delete(data.msg_id);
        }

        this._appendResultLine(exitCode);
    }

    // ========== 心跳 & 重连 ==========

    _startHeartbeat() {
        this._stopHeartbeat();
        this._heartbeatTimer = setInterval(() => {
            this._sendWs('ping', {});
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

    _sendWs(type, data) {
        if (!this._ws || this._ws.readyState !== WebSocket.OPEN) return false;
        this._ws.send(JSON.stringify({ type, data }));
        return true;
    }

    // ========== HTTP API ==========

    async _fetchApi(action, params = {}) {
        return Auth.fetchApi(API_BASE, action, params);
    }

    // 下发命令给Agent
    async sendCommand(command, args = []) {
        if (this._status !== STATUS.ONLINE) {
            showToast('Agent不在线', { type: 'warning' });
            return;
        }

        try {
            const result = await this._fetchApi('sendCommand', { command, args });
            const msgId = result.data.msg_id;

            this._pendingCommands.set(msgId, { command, args, startTime: Date.now() });
            this._appendCommandLine(command, args);

            // 记录命令历史
            const fullCmd = command + (args.length ? ' ' + args.join(' ') : '');
            this._commandHistory.push(fullCmd);
            this._historyIndex = this._commandHistory.length;
        } catch (error) {
            showToast(error.message || '发送命令失败', { type: 'error' });
        }
    }

    // 通知Agent更新
    async sendUpdate() {
        if (this._status !== STATUS.ONLINE) {
            showToast('Agent不在线', { type: 'warning' });
            return;
        }

        try {
            await this._fetchApi('sendUpdate', {});
            showToast('已发送更新通知', { type: 'success' });
        } catch (error) {
            showToast(error.message || '发送更新通知失败', { type: 'error' });
        }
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
        this._updateInputState();
    }

    // ========== UI渲染 ==========

    _renderUI() {
        this._container.innerHTML =
            '<div class="cli-panel">' +
                '<div class="cli-status-bar">' +
                    '<span class="cli-status-dot" id="cliStatusDot"></span>' +
                    '<span class="cli-status-text" id="cliStatusText">离线</span>' +
                    '<span class="cli-agent-info" id="cliAgentInfo"></span>' +
                    '<button class="cli-btn cli-btn-update" id="cliBtnUpdate">更新Agent</button>' +
                '</div>' +
                '<div class="cli-output" id="cliOutput"></div>' +
                '<div class="cli-input-bar">' +
                    '<span class="cli-prompt">$</span>' +
                    '<input type="text" class="cli-input" id="cliInput" placeholder="输入命令..." autocomplete="off">' +
                    '<button class="cli-btn cli-btn-send" id="cliBtnSend">发送</button>' +
                '</div>' +
            '</div>';

        this._outputEl = this._container.querySelector('#cliOutput');
        this._inputEl = this._container.querySelector('#cliInput');

        // 事件绑定
        this._container.querySelector('#cliBtnSend').addEventListener('click', () => this._onSend());
        this._inputEl.addEventListener('keydown', (e) => this._onInputKeydown(e));
        this._container.querySelector('#cliBtnUpdate').addEventListener('click', () => this.sendUpdate());

        this._updateStatusBar();
        this._updateInputState();
    }

    _updateStatusBar() {
        if (!this._container) return;

        const dot = this._container.querySelector('#cliStatusDot');
        const text = this._container.querySelector('#cliStatusText');
        const info = this._container.querySelector('#cliAgentInfo');
        const updateBtn = this._container.querySelector('#cliBtnUpdate');

        if (!dot) return;

        dot.className = 'cli-status-dot ' + this._status;

        switch (this._status) {
            case STATUS.ONLINE:
                text.textContent = '在线';
                info.textContent = (this._agentInfo?.os || '') + '/' + (this._agentInfo?.arch || '') + '  v' + (this._agentInfo?.version || '');
                updateBtn.style.display = '';
                break;
            case STATUS.OFFLINE:
                text.textContent = '离线';
                info.textContent = '';
                updateBtn.style.display = 'none';
                break;
            case STATUS.UPDATING:
                text.textContent = '更新中';
                info.textContent = '';
                updateBtn.style.display = 'none';
                break;
        }
    }

    _updateInputState() {
        if (!this._inputEl) return;
        this._inputEl.disabled = this._status !== STATUS.ONLINE;
        if (this._status === STATUS.ONLINE) {
            this._inputEl.focus();
        }
    }

    _appendCommandLine(command, args) {
        const line = document.createElement('div');
        line.className = 'cli-line cli-line-command';
        line.textContent = '$ ' + command + (args.length ? ' ' + args.join(' ') : '');
        this._outputEl.appendChild(line);
        this._scrollToBottom();
    }

    _appendOutputLine(content) {
        const line = document.createElement('div');
        line.className = 'cli-line cli-line-output';
        line.textContent = content;
        this._outputEl.appendChild(line);
        this._scrollToBottom();
    }

    _appendResultLine(exitCode) {
        const line = document.createElement('div');
        line.className = 'cli-line cli-line-result';
        line.textContent = '[退出码: ' + exitCode + ']';
        this._outputEl.appendChild(line);
        this._scrollToBottom();
    }

    _appendSystemLine(text) {
        const line = document.createElement('div');
        line.className = 'cli-line cli-line-system';
        line.textContent = '--- ' + text + ' ---';
        this._outputEl.appendChild(line);
        this._scrollToBottom();
    }

    _scrollToBottom() {
        requestAnimationFrame(() => {
            this._outputEl.scrollTop = this._outputEl.scrollHeight;
        });
    }

    // ========== 事件处理 ==========

    _onSend() {
        const input = this._inputEl.value.trim();
        if (!input) return;

        const { command, args } = this._parseCommand(input);
        this._inputEl.value = '';
        this.sendCommand(command, args);
    }

    _onInputKeydown(e) {
        if (e.key === 'Enter') {
            e.preventDefault();
            this._onSend();
        } else if (e.key === 'ArrowUp') {
            e.preventDefault();
            this._historyPrev();
        } else if (e.key === 'ArrowDown') {
            e.preventDefault();
            this._historyNext();
        }
    }

    // 解析命令字符串为 command + args
    _parseCommand(input) {
        const parts = input.split(/\s+/);
        return {
            command: parts[0] || '',
            args: parts.slice(1)
        };
    }

    _historyPrev() {
        if (this._historyIndex > 0) {
            this._historyIndex--;
            this._inputEl.value = this._commandHistory[this._historyIndex] || '';
        }
    }

    _historyNext() {
        if (this._historyIndex < this._commandHistory.length - 1) {
            this._historyIndex++;
            this._inputEl.value = this._commandHistory[this._historyIndex] || '';
        } else {
            this._historyIndex = this._commandHistory.length;
            this._inputEl.value = '';
        }
    }
}

// 全局单例
export const longCli = new LongCli();
