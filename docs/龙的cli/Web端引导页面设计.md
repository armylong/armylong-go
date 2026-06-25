# Web 端引导页面设计

## 定位

Web 端引导页面是用户进入后看到的页面，核心作用是引导用户安装并启动 Agent，以及通过 xterm.js 终端与 Agent 交互。

龙的 cli 是通用远程命令执行能力，操作按钮配置由上层业务（如龙的任务）定义，cli 本身不关心。

## 页面布局

```
┌─────────────────────────────────────────────────┐
│  ─── 状态栏 ───                                  │
│  🟢 在线  darwin/arm64  v0.0.1                   │
├─────────────────────────────────────────────────┤
│                                                  │
│  ┌────────────────────────────────────────────┐ │
│  │                                            │ │
│  │  xterm.js 终端                             │ │
│  │  $ ls -l                                   │ │
│  │  total 0                                    │ │
│  │  drwxr-xr-x  2 user  staff  64 Jun 25 ... │ │
│  │  $ _                                       │ │
│  │                                            │ │
│  └────────────────────────────────────────────┘ │
│                                                  │
└─────────────────────────────────────────────────┘
```

页面由两部分组成：
1. **状态栏**：显示 Agent 在线/离线/更新中状态，以及系统信息
2. **xterm.js 终端**：真实终端体验，支持 Tab 补齐、Ctrl+C、方向键历史、颜色渲染

## 状态栏

状态栏始终显示在终端上方，包含：

| 元素 | 说明 |
|------|------|
| 状态指示灯 | 圆点，颜色表示状态 |
| 状态文字 | 在线 / 离线 / 更新中 |
| Agent 信息 | os/arch + 版本号（仅在线时显示） |

### 状态样式

| 状态 | 指示灯颜色 | 文字 | 说明 |
|------|-----------|------|------|
| 在线 | 🟢 绿色（带发光） | 在线 | Agent 已连接，可交互 |
| 离线 | ⚫ 灰色 | 离线 | Agent 未连接 |
| 更新中 | 🟡 黄色（闪烁） | 更新中 | Agent 正在更新 |

## xterm.js 终端

### 功能

- 真实终端体验，接近本地终端
- 支持 Tab 补齐、Ctrl+C 中断、方向键历史
- 支持颜色渲染（ANSI 转义序列）
- 自适应容器大小（FitAddon）
- 光标闪烁

### 配置

```javascript
this._term = new Terminal({
    cursorBlink: true,
    fontSize: 14,
    fontFamily: "'Menlo', 'Monaco', 'Courier New', monospace",
    theme: {
        background: '#1e1e2e',
        foreground: '#d4d4d4',
        cursor: '#d4d4d4',
        // ... Catppuccin Mocha 配色
    },
    allowProposedApi: true
});
```

### 交互流程

```
用户在 xterm.js 按键
       │
       ▼ xterm.js onData 回调
WS 发送 long_cli_web_input({input: 按键})
       │
       ▼ 服务端转发为 long_cli_shell_input 给 Agent
Agent 写入 pty
       │
       ▼ pty 输出（base64编码）
WS 发送 long_cli_output({content: base64编码的输出})
       │
       ▼ 服务端转发给前端
前端 base64 解码 → xterm.js write() 渲染
```

### CDN 依赖

```html
<link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/xterm@5.3.0/css/xterm.css">
<script src="https://cdn.jsdelivr.net/npm/xterm@5.3.0/lib/xterm.js"></script>
<script src="https://cdn.jsdelivr.net/npm/xterm-addon-fit@0.8.0/lib/xterm-addon-fit.js"></script>
```

## WS 通信

### 前端连接 WS

```javascript
const url = `${protocol}//${location.host}/ws/long_cli_web?token=${token}`;
this._ws = new WebSocket(url);
```

### WS 端点

| 端点 | 用途 |
|------|------|
| `/ws/long_cli_web` | 前端连接（既收又发） |
| `/ws/long_cli_agent` | Agent 连接 |

### 前端发送的消息

| type | 说明 |
|------|------|
| `long_cli_web_input` | 终端按键输入，服务端转发为 `long_cli_shell_input` 给 Agent |
| `ping` | 心跳 |

### 前端监听的消息

| type | 处理 |
|------|------|
| `long_cli_status` | 更新状态栏（在线/离线/更新中），含 os/arch/version；收到 online 时自动发空字符串触发 Agent 启动 shell |
| `long_cli_output` | base64 解码后写入 xterm.js（终端原始输出） |
| `long_cli_result` | 在终端末尾显示退出码（一次性命令模式） |

## HTTP 接口

| 接口 | 方法 | 说明 |
|------|------|------|
| `/api/long_cli/getAgentStatus` | POST | 查询 Agent 在线状态（页面加载时调用一次） |

> 注意：下发命令和更新通知已改为 WS 透传，不再需要 HTTP 接口。

## 页面数据流

```
服务端
  │
  ├── HTTP API ──▶ 页面加载时查询 Agent 状态（初始状态）
  │
  └── WS /ws/long_cli_web ──▶ 实时推送 Agent 状态变更、终端输出、执行结果
                    ◀──────── 前端发送终端按键输入
```

## 组件化设计

龙的 cli 前端是可复用组件，既可以嵌入其他页面，也有独立页面：

- **公共组件**：`/static/_common/long-cli.js` + `long-cli.css`
- **独立页面**：`/static/long-cli/index.html`

使用方式：

```javascript
// 嵌入其他页面
import { longCli } from '/static/_common/long-cli.js';
longCli.init(document.getElementById('cliContainer'));

// 销毁
longCli.destroy();
```

## Agent 状态指示

| 状态 | 图标 | 颜色 | 说明 |
|------|------|------|------|
| 离线 | ⚫ | 灰色 | Agent 未连接 |
| 在线 | 🟢 | 绿色（带发光） | Agent 已连接，可交互 |
| 更新中 | 🟡 | 黄色（闪烁） | Agent 正在更新 |

## 自动重连

前端 WS 断开后自动重连，使用指数退避策略：

```javascript
const delay = Math.min(
    RECONNECT_BASE_DELAY * Math.pow(2, this._reconnectAttempts),
    RECONNECT_MAX_DELAY  // 30s
);
```

重连成功后自动恢复终端交互。

## 待讨论

- [ ] 终端输出是否需要持久化（刷新页面后还能看到历史输出）？
- [ ] 是否支持同时连接多个 Agent？
- [ ] Agent 离线后是否显示安装引导？
- [ ] 是否需要展示 Agent 的资源占用（CPU/内存）？
