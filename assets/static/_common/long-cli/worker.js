// long-cli SharedWorker
// 全局唯一WS连接，跨页面共享，页面切换不断连
// 职责：连接管理、心跳保活、自动重连、消息分发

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

let ws = null;              // WebSocket实例
let status = STATUS.OFFLINE;// 当前Agent状态
let agentInfo = null;       // Agent信息
let reconnectAttempts = 0;
let reconnectTimer = null;
let heartbeatTimer = null;
let manualClose = false;
let lastToken = '';         // 最近一次连接用的token，重连时复用
let lastOrigin = '';        // 最近一次连接的页面origin，重连时复用

// 连接的页面端口列表
const ports = [];

// ========== 页面端口管理 ==========

self.onconnect = (event) => {
    const port = event.ports[0];
    ports.push(port);

    // 新页面连上来，如果有真实数据则推送当前状态，否则让页面通过HTTP查询
    if (agentInfo) {
        sendToPort(port, { type: '_status', data: agentInfo });
    }

    port.onmessage = (e) => {
        handlePageMessage(port, e.data);
    };

    port.onclose = () => {
        const idx = ports.indexOf(port);
        if (idx > -1) ports.splice(idx, 1);
    };

    // 启动错误时也清理
    port.onerror = () => {
        const idx = ports.indexOf(port);
        if (idx > -1) ports.splice(idx, 1);
    };
};

// 向单个端口发消息
function sendToPort(port, msg) {
    try { port.postMessage(msg); } catch (e) {}
}

// 向所有端口广播消息
function broadcast(msg) {
    for (const port of ports) {
        sendToPort(port, msg);
    }
}

// ========== 页面发来的消息处理 ==========

function handlePageMessage(port, msg) {
    switch (msg.type) {
        case '_connect':
            // 页面请求建立WS连接，传入token和origin
            connectWs(msg.token, msg.origin);
            break;
        case '_disconnect':
            // 页面请求断开（当所有页面都断开时才真正关闭WS）
            manualClose = true;
            clearReconnect();
            stopHeartbeat();
            if (ws) { ws.close(); ws = null; }
            setStatus(STATUS.OFFLINE);
            break;
        case '_send':
            // 页面转发WS消息
            sendWs(msg.data);
            break;
        case '_query_status':
            // 页面请求当前状态
            sendToPort(port, { type: '_status', data: agentInfo });
            break;
    }
}

// ========== WebSocket连接管理 ==========

function connectWs(token, origin) {
    if (ws && (ws.readyState === WebSocket.CONNECTING || ws.readyState === WebSocket.OPEN)) {
        return;
    }
    if (!token) return;

    manualClose = false;
    lastToken = token;
    if (origin) lastOrigin = origin;

    // 用页面传来的origin构造WS地址
    const wsOrigin = lastOrigin || self.location.origin;
    const protocol = wsOrigin.startsWith('https') ? 'wss:' : 'ws:';
    const host = wsOrigin.replace(/^https?:\/\//, '');
    const url = `${protocol}//${host}${WS_PATH}?token=${token}`;

    ws = new WebSocket(url);

    ws.onopen = () => {
        reconnectAttempts = 0;
        startHeartbeat();
        // WS连上后，如果之前Agent在线，触发shell恢复
        if (status === STATUS.ONLINE) {
            sendWs({ to: 'agent', type: 'long_cli_shell_input', data: { input: '' } });
        }
    };

    ws.onmessage = (event) => {
        try {
            const msg = JSON.parse(event.data);
            handleWsMessage(msg);
        } catch (e) {}
    };

    ws.onclose = () => {
        stopHeartbeat();
        if (!manualClose) {
            scheduleReconnect();
        }
    };

    ws.onerror = () => {
        if (ws) ws.close();
    };
}

// 处理服务端WS消息
function handleWsMessage(msg) {
    switch (msg.type) {
        case 'long_cli_status':
            if (msg.data) {
                agentInfo = msg.data;
                setStatus(msg.data.status || STATUS.OFFLINE);
            }
            break;
        case 'long_cli_shell_output':
        case 'long_cli_command_result':
            // 直接转发给所有页面，由页面自行处理
            broadcast(msg);
            break;
    }
}

// 发送WS消息
function sendWs(msg) {
    if (!ws || ws.readyState !== WebSocket.OPEN) return false;
    if (!msg.from) msg.from = 'web';
    ws.send(JSON.stringify(msg));
    return true;
}

// ========== 状态管理 ==========

function setStatus(newStatus) {
    status = newStatus;
    broadcast({ type: '_status', data: agentInfo });
}

// ========== 心跳 & 重连 ==========

function startHeartbeat() {
    stopHeartbeat();
    heartbeatTimer = setInterval(() => {
        sendWs({ to: 'server', type: 'ping', data: {} });
    }, HEARTBEAT_INTERVAL);
}

function stopHeartbeat() {
    if (heartbeatTimer) {
        clearInterval(heartbeatTimer);
        heartbeatTimer = null;
    }
}

function scheduleReconnect() {
    if (reconnectTimer) return;
    const delay = Math.min(
        RECONNECT_BASE_DELAY * Math.pow(2, reconnectAttempts),
        RECONNECT_MAX_DELAY
    );
    reconnectAttempts++;
    reconnectTimer = setTimeout(() => {
        reconnectTimer = null;
        connectWs(lastToken, lastOrigin);
    }, delay);
}

function clearReconnect() {
    if (reconnectTimer) {
        clearTimeout(reconnectTimer);
        reconnectTimer = null;
    }
    reconnectAttempts = 0;
}
