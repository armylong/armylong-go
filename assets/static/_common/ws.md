# ws.js — WebSocket 通用组件

基于原生 WebSocket 的连接管理器，提供自动重连、消息分发、心跳保活等能力。

## 引入

```javascript
import { ws, WS_STATUS, WS_PATH } from '/static/_common/ws.js';
```

## API

### 连接管理

| 方法 | 说明 |
|---|---|
| `ws.connect(path)` | 建立 WebSocket 连接，path 为 WS 端点路径（如 `WS_PATH.LONG_CHAT`），自动从 `Auth.getToken()` 获取 token |
| `ws.disconnect()` | 断开连接，不自动重连 |
| `ws.status` | 当前连接状态：`connecting` / `open` / `closed` |
| `ws.onStatusChange(callback)` | 监听连接状态变化 |

### WS 端点路径常量

```javascript
export const WS_PATH = {
    LONG_CHAT: '/ws/long_chat',   // 龙聊
    LONG_TASK: '/ws/long_task',   // 龙的任务
};
```

各业务使用对应常量，不自己写字符串。

### 消息收发

| 方法 | 说明 |
|---|---|
| `ws.on(type, handler)` | 注册消息处理器，`handler(data)` 接收 data 字段 |
| `ws.off(type, handler)` | 取消注册，不传 handler 则清除该 type 所有处理器 |
| `ws.send(type, data)` | 发送消息，返回 `true`/`false` 表示是否发送成功 |

## 使用示例

### 龙聊

```javascript
import { ws, WS_STATUS, WS_PATH } from '/static/_common/ws.js';

// 连接龙聊 WS
ws.connect(WS_PATH.LONG_CHAT);

// 接收消息
ws.on('long_chat', (data) => {
    console.log('收到聊天消息:', data);
});

// 监听连接状态
ws.onStatusChange((status) => {
    if (status === WS_STATUS.OPEN) {
        console.log('已连接');
    }
});
```

### 龙的任务

```javascript
import { ws, WS_STATUS, WS_PATH } from '/static/_common/ws.js';

// 连接龙的任务 WS
ws.connect(WS_PATH.LONG_TASK);

// 接收 Agent 状态
ws.on('status', (data) => {
    console.log('Agent 状态变更:', data);
});

// 发送命令
ws.send('command', { action_id: 'deploy', args: ['--env', 'prod'] });
```

### 页面卸载时清理

```javascript
// 注册处理器
ws.on('long_chat', onChatMessage);

// 页面卸载时取消注册，避免内存泄漏
window.addEventListener('beforeunload', () => {
    ws.off('long_chat', onChatMessage);
});
```

## 内置机制

### 自动重连

断线后自动重连，指数退避策略：

- 首次重连延迟 1s，每次翻倍，最大 30s
- 调用 `disconnect()` 不会自动重连

### 心跳保活

连接建立后每 30s 发送一次 `ping` 消息，配合服务端 60s `ReadDeadline` 检测断开。

### 消息格式

发送和接收统一格式：

```json
{
  "type": "消息类型",
  "data": { ... }
}
```

- `type`：消息类别，决定路由到哪个处理器
- `data`：消息内容，由业务层定义具体结构

### 协议自适应

自动根据页面协议选择 `ws://` 或 `wss://`。
