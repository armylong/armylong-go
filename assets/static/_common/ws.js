import { Auth } from '/static/_common/auth.js';

// 重连基础延迟（毫秒），指数退避起始值
const RECONNECT_BASE_DELAY = 1000;
// 重连最大延迟（毫秒），指数退避上限
const RECONNECT_MAX_DELAY = 30000;
// 心跳发送间隔（毫秒），配合服务端60s ReadDeadline
const HEARTBEAT_INTERVAL = 30000;

// 连接状态枚举
export const WS_STATUS = {
    CONNECTING: 'connecting',
    OPEN: 'open',
    CLOSED: 'closed'
};

// WS端点路径常量
export const WS_PATH = {
    LONG_CHAT: '/ws/long_chat',
    LONG_CLI_WEB: '/ws/long_cli_web',
    LONG_CLI_AGENT: '/ws/long_cli_agent',
};

// WebSocket连接管理器
// 提供自动重连、消息分发、心跳保活等能力
class WsManager {
    constructor() {
        this._ws = null;                // 原生WebSocket实例
        this._handlers = {};            // 消息处理器注册表，type → [handler, ...]
        this._status = WS_STATUS.CLOSED;// 当前连接状态
        this._reconnectAttempts = 0;    // 当前重连尝试次数
        this._reconnectTimer = null;    // 重连定时器
        this._heartbeatTimer = null;    // 心跳定时器
        this._manualClose = false;      // 是否主动断开，主动断开不自动重连
        this._onStatusChange = null;    // 连接状态变化回调
    }

    // 建立WebSocket连接
    // path: WS端点路径，如 '/ws/long_chat'、'/ws/long_task'
    // 自动从Auth获取token，根据页面协议选择ws/wss
    // 已连接或正在连接时重复调用不会创建新连接
    connect(path) {
        if (this._ws && (this._ws.readyState === WebSocket.CONNECTING || this._ws.readyState === WebSocket.OPEN)) {
            return;
        }

        const token = Auth.getToken();
        if (!token) {
            return;
        }

        this._manualClose = false;
        this._setStatus(WS_STATUS.CONNECTING);

        const protocol = location.protocol === 'https:' ? 'wss:' : 'ws:';
        const url = `${protocol}//${location.host}${path}?token=${token}`;

        this._ws = new WebSocket(url);

        // 连接成功：重置重连计数，启动心跳
        this._ws.onopen = () => {
            this._reconnectAttempts = 0;
            this._setStatus(WS_STATUS.OPEN);
            this._startHeartbeat();
        };

        // 收到消息：按type分发到对应处理器，传入完整消息对象
        this._ws.onmessage = (event) => {
            try {
                const msg = JSON.parse(event.data);
                if (msg.type && this._handlers[msg.type]) {
                    this._handlers[msg.type].forEach(handler => handler(msg));
                }
            } catch (e) {}
        };

        // 连接关闭：停止心跳，非主动断开则自动重连
        this._ws.onclose = () => {
            this._stopHeartbeat();
            this._setStatus(WS_STATUS.CLOSED);
            if (!this._manualClose) {
                this._scheduleReconnect();
            }
        };

        // 连接错误：关闭连接，触发onclose后自动重连
        this._ws.onerror = () => {
            this._ws.close();
        };
    }

    // 断开连接，不自动重连
    disconnect() {
        this._manualClose = true;
        this._clearReconnect();
        this._stopHeartbeat();
        if (this._ws) {
            this._ws.close();
            this._ws = null;
        }
        this._setStatus(WS_STATUS.CLOSED);
    }

    // 注册消息处理器
    // type: 消息类型，对应服务端Message.Type
    // handler: 回调函数，接收data参数
    on(type, handler) {
        if (!this._handlers[type]) {
            this._handlers[type] = [];
        }
        this._handlers[type].push(handler);
    }

    // 取消注册消息处理器
    // 传handler则移除指定处理器，不传则清除该type所有处理器
    off(type, handler) {
        if (!this._handlers[type]) return;
        if (handler) {
            this._handlers[type] = this._handlers[type].filter(h => h !== handler);
        } else {
            delete this._handlers[type];
        }
    }

    // 发送消息
    // msg: 消息对象 { to, type, data }，from 自动填充为 'web'
    // 返回true表示发送成功，false表示连接未就绪
    send(msg) {
        if (!this._ws || this._ws.readyState !== WebSocket.OPEN) {
            return false;
        }
        msg.from = 'web';
        this._ws.send(JSON.stringify(msg));
        return true;
    }

    // 获取当前连接状态
    get status() {
        return this._status;
    }

    // 注册连接状态变化回调
    onStatusChange(callback) {
        this._onStatusChange = callback;
    }

    // 更新连接状态并触发回调
    _setStatus(status) {
        this._status = status;
        if (this._onStatusChange) {
            this._onStatusChange(status);
        }
    }

    // 调度重连，指数退避：1s, 2s, 4s, 8s, ... 最大30s
    _scheduleReconnect() {
        if (this._reconnectTimer) return;
        const delay = Math.min(
            RECONNECT_BASE_DELAY * Math.pow(2, this._reconnectAttempts),
            RECONNECT_MAX_DELAY
        );
        this._reconnectAttempts++;
        this._reconnectTimer = setTimeout(() => {
            this._reconnectTimer = null;
            this.connect();
        }, delay);
    }

    // 清除重连定时器，重置重连计数
    _clearReconnect() {
        if (this._reconnectTimer) {
            clearTimeout(this._reconnectTimer);
            this._reconnectTimer = null;
        }
        this._reconnectAttempts = 0;
    }

    // 启动心跳，每30s发送一次ping，配合服务端60s ReadDeadline保活
    _startHeartbeat() {
        this._stopHeartbeat();
        this._heartbeatTimer = setInterval(() => {
            this.send({ to: 'server', type: 'ping', data: {} });
        }, HEARTBEAT_INTERVAL);
    }

    // 停止心跳
    _stopHeartbeat() {
        if (this._heartbeatTimer) {
            clearInterval(this._heartbeatTimer);
            this._heartbeatTimer = null;
        }
    }
}

// 全局单例
export const ws = new WsManager();
