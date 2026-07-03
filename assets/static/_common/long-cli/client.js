import { Auth } from '/static/_common/auth.js';

// long-cli 客户端
// 通过 SharedWorker 共享WS连接，所有页面复用同一条连接
// 提供：状态订阅、一次性命令、shell交互

// Agent状态枚举
export const CLI_STATUS = {
    ONLINE: 'online',
    OFFLINE: 'offline',
    UPDATING: 'updating'
};

// WS消息类型常量
export const CLI_MSG_TYPE = {
    SHELL_INPUT: 'long_cli_shell_input',
    SHELL_OUTPUT: 'long_cli_shell_output',
    SHELL_RESIZE: 'long_cli_shell_resize',
    COMMAND: 'long_cli_command',
    COMMAND_RESULT: 'long_cli_command_result',
    STATUS: 'long_cli_status'
};

const WORKER_URL = '/static/_common/long-cli/worker.js';

class LongCliClient {
    constructor() {
        this._worker = null;           // SharedWorker端口
        this._status = CLI_STATUS.OFFLINE;
        this._agentInfo = null;
        this._statusCallbacks = [];    // 状态变更回调列表
        this._msgCallbacks = {};       // 消息类型 → 回调列表
        this._pendingCommands = {};    // msgId → { resolve, reject }，等待中的一次性命令
        this._msgIdCounter = 0;        // 消息id自增
        this._connected = false;       // 是否已连接Worker
    }

    // ========== 生命周期 ==========

    // 连接SharedWorker并建立WS连接
    connect() {
        if (this._connected) return;
        this._connected = true;

        this._worker = new SharedWorker(WORKER_URL, 'long-cli-ws');
        this._worker.port.onmessage = (e) => {
            this._handleWorkerMessage(e.data);
        };
        this._worker.port.start();

        // 请求建立WS连接，传入origin供Worker构造WS地址
        const token = Auth.getToken();
        if (token) {
            this._worker.port.postMessage({ type: '_connect', token, origin: location.origin });
        }

        // 通过HTTP API查询初始状态（Worker无法主动查询HTTP）
        this._queryStatus();
    }

    // 断开连接，清理所有回调和待处理命令
    disconnect() {
        this._connected = false;
        if (this._worker) {
            this._worker.port.postMessage({ type: '_disconnect' });
            this._worker.port.close();
            this._worker = null;
        }
        this._statusCallbacks = [];
        this._msgCallbacks = {};
        // 拒绝所有等待中的命令
        for (const msgId of Object.keys(this._pendingCommands)) {
            this._pendingCommands[msgId].reject(new Error('连接已断开'));
        }
        this._pendingCommands = {};
    }

    // ========== 状态 ==========

    // 获取当前Agent状态
    get status() {
        return this._status;
    }

    // 获取Agent信息
    get agentInfo() {
        return this._agentInfo;
    }

    // 订阅状态变更
    onStatusChange(callback) {
        this._statusCallbacks.push(callback);
        // 立即回调一次当前状态
        callback(this._status, this._agentInfo);
    }

    // 取消状态订阅
    offStatusChange(callback) {
        this._statusCallbacks = this._statusCallbacks.filter(cb => cb !== callback);
    }

    // ========== 消息订阅 ==========

    // 订阅WS消息
    on(type, callback) {
        if (!this._msgCallbacks[type]) {
            this._msgCallbacks[type] = [];
        }
        this._msgCallbacks[type].push(callback);
    }

    // 取消消息订阅
    off(type, callback) {
        if (!this._msgCallbacks[type]) return;
        this._msgCallbacks[type] = this._msgCallbacks[type].filter(cb => cb !== callback);
    }

    // ========== 一次性命令 ==========

    // 发送一次性命令，返回Promise，结果包含 exit_code 和 output
    sendCommand(command) {
        return new Promise((resolve, reject) => {
            const msgId = `cmd_${++this._msgIdCounter}_${Date.now()}`;
            this._pendingCommands[msgId] = { resolve, reject, output: '' };

            const sent = this._sendToWorker({
                to: 'agent',
                type: CLI_MSG_TYPE.COMMAND,
                data: { msg_id: msgId, command }
            });

            if (!sent) {
                delete this._pendingCommands[msgId];
                reject(new Error('Agent不在线或连接未就绪'));
            }
        });
    }

    // ========== Shell交互 ==========

    // 发送终端按键输入
    sendShellInput(input) {
        if (this._status !== CLI_STATUS.ONLINE) return false;
        return this._sendToWorker({
            to: 'agent',
            type: CLI_MSG_TYPE.SHELL_INPUT,
            data: { input }
        });
    }

    // 发送终端窗口大小变更
    sendShellResize(cols, rows) {
        return this._sendToWorker({
            to: 'agent',
            type: CLI_MSG_TYPE.SHELL_RESIZE,
            data: { cols, rows }
        });
    }

    // ========== HTTP API ==========

    async _fetchApi(action, params = {}) {
        return Auth.fetchApi('/long_cli', action, params);
    }

    // 查询Agent在线状态（HTTP接口）
    async _queryStatus() {
        try {
            const result = await this._fetchApi('getAgentStatus', {});
            if (result.data.online) {
                this._agentInfo = result.data;
                this._setStatus(CLI_STATUS.ONLINE);
            } else {
                this._setStatus(CLI_STATUS.OFFLINE);
            }
        } catch (e) {}
    }

    // ========== 内部方法 ==========

    // 处理Worker发来的消息
    _handleWorkerMessage(msg) {
        if (msg.type === '_status') {
            // Worker推送的状态变更
            if (msg.data.agentInfo) {
                this._agentInfo = msg.data.agentInfo;
            }
            this._setStatus(msg.data.status);
            return;
        }

        // 处理一次性命令的消息（实时输出和最终结果共用同一个类型）
        if (msg.type === CLI_MSG_TYPE.COMMAND_RESULT) {
            const data = msg.data;
            if (data && data.msg_id && this._pendingCommands[data.msg_id]) {
                if (data.exit_code !== undefined) {
                    // 最终结果：有exit_code字段
                    const pending = this._pendingCommands[data.msg_id];
                    delete this._pendingCommands[data.msg_id];
                    pending.resolve({
                        exit_code: data.exit_code,
                        output: data.output || pending.output || ''
                    });
                } else {
                    // 实时输出：只有msg_id和content
                    this._pendingCommands[data.msg_id].output += (data.content || '') + '\n';
                }
            }
        }

        // 分发给消息订阅者
        if (msg.type && this._msgCallbacks[msg.type]) {
            this._msgCallbacks[msg.type].forEach(cb => cb(msg.data));
        }
    }

    // 更新状态并通知回调
    _setStatus(newStatus) {
        this._status = newStatus;
        this._statusCallbacks.forEach(cb => cb(newStatus, this._agentInfo));
    }

    // 发送消息给Worker
    _sendToWorker(msg) {
        if (!this._worker) return false;
        this._worker.port.postMessage({ type: '_send', data: msg });
        return true;
    }
}

// 全局单例
export const longCliClient = new LongCliClient();
