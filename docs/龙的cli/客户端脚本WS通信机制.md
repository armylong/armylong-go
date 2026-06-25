# 客户端脚本 WS 通信机制

## 连接流程

```
Agent 启动
   │
   ├── 本地有 token？
   │     ├── 有 → 直接连 WS
   │     └── 没有 → 走浏览器授权流程
   │
   ▼
WS 连接: ws://xxx/ws/long_cli_agent?token=xxx&os=darwin&arch=arm64&version=0.0.1
   │  （连接即注册，os/arch/version 通过 query 参数传入）
   │
   ├── 连接成功 → 服务端自动注册 Agent 信息 → 通知前端 online
   │                → 服务端对比版本，落后则自动推更新
   │                → Agent 不启动 shell（延迟启动，等前端触发）
   └── 401 → token 无效 → 走浏览器授权流程
```

## 连接即注册

Agent 连接 WS 时，通过 query 参数携带系统信息：

```
ws://xxx/ws/long_cli_agent?token=xxx&os=darwin&arch=arm64&version=0.0.1
```

服务端在 `LongCliHandleAgentWebSocket` 中直接读取 query 参数，连接成功即注册，不需要 Agent 单独发 register 消息。

好处：
- 少一次消息交互，前端更快收到 online 通知
- Agent 代码更简单，不需要构造 register 消息

### 自动版本对比

Agent 连接时，服务端自动对比版本号（`config.LongCliLatestVersion()`）：

```
Agent 连接 → 上报 version → 服务端对比
  ├── 版本一致 → 正常工作
  └── 版本落后 → 推送 long_cli_update 给 Agent + 推送 updating 状态给前端
```

不需要前端手动触发更新，服务端在连接时自动判断。

## 浏览器授权流程

Agent 没有本地 token 或 token 失效时，通过浏览器授权获取 token：

```
1. Agent 开本地 HTTP 服务（localhost:随机端口）
2. Agent 调起系统默认浏览器，打开授权页
   URL: https://xxx.com/auth/login?callback=http://localhost:{port}/callback
3. 用户在浏览器登录
4. 登录成功，服务端 302 跳转到 http://localhost:{port}/callback?token=xxx
5. Agent 本地 HTTP 服务收到 token
6. Agent 保存 token 到本地文件（~/.armylong/token）
7. 用 token 连接 WS
```

callback 白名单校验：只允许 `localhost` / `127.0.0.1`，防止开放重定向漏洞。

## Token 生命周期

### 连接时验一次

WS 只在建立连接时验证 token，连上后不再验：

```
请求带 token → LoadUserByToken() → 有效 → 建立连接
                                → 无效 → 401
```

### 三种断开场景

| 场景 | 服务端行为 | 客户端行为 |
|------|-----------|-----------|
| 网络波动 | 连接断开 | 自动重连 → 连接成功 → 继续 |
| 被踢/禁用 | 主动关 WS + 删 token + 删缓存 | 自动重连 → 401 → 重新授权 |
| Token 自然过期 | 不处理已连接的 WS | 连着不管，断开重连时 → 401 → 重新授权 |

### 客户端不需要区分断开原因

从客户端角度看，所有断开都是"连接断了"，统一处理：

```
WS 断开
   │
   ▼
尝试重连
   │
   ├── 连上了 → 网络波动，继续工作 ✅
   └── 401 → token 没了
              │
              ▼
         重新走浏览器授权
              │
              ├── 授权成功 → 拿新 token → 重连 ✅
              └── 授权失败 → 账号被禁用，提示用户退出
```

## 为什么不在每条消息里验 Token

| 方案 | 性能 | 实时性 | 复杂度 |
|------|------|--------|--------|
| 每条消息验 token | 低（每条消息查缓存） | 踢人即时生效 | 高 |
| 连接时验 + 踢人主动关 WS | 高（只查一次） | 踢人即时生效 | 低 |

WS 是长连接，连接本身就是已认证的会话，不需要每条消息重复验。踢人时服务端主动关连接，既即时又高效。

## 服务端改动点

当前龙聊的 WS 踢人后不会关闭已建立的连接，需要增加：

```
Kickoff() 执行时：
  1. 删 DB token 记录
  2. 删缓存
  3. 关闭该用户的 WS 连接 ← 新增
```

## 客户端重连策略

指数退避：1s → 2s → 4s → 8s → 16s → 30s（封顶）

```go
func (a *Agent) reconnectDelay() time.Duration {
    delay := reconnectBaseDelay // 1s
    for i := 0; i < a.reconnectAttempts; i++ {
        delay *= 2
        if delay >= reconnectMaxDelay { // 30s
            delay = reconnectMaxDelay
            break
        }
    }
    return delay
}
```

遇到 401 时停止重连，转为浏览器授权流程：

```
重连失败
   │
   ├── 非 401（网络问题）→ 继续指数退避重连
   └── 401（token 无效）→ 停止重连 → 走浏览器授权
```

重连时自动带上 os/arch/version 参数，连接即注册，不需要额外操作。

## 消息路由

### Agent 端消息路由

Agent 使用 handler 注册模式路由收到的消息：

```go
agent.RegisterHandler(config.WsTypeLongCliCommand, agent.handleCommand)      // 一次性命令
agent.RegisterHandler(config.WsTypeLongCliShellInput, agent.handleShellInput) // 终端按键输入
agent.RegisterHandler(config.WsTypeLongCliUpdate, agent.handleUpdate)        // 更新通知
```

收到消息后按 `type` 字段路由到对应的处理函数。

### 服务端消息路由

**`/ws/long_cli_agent` handler**：解析 Agent 消息，按 type 路由：

- `long_cli_output` → 转发给前端
- `long_cli_result` → 转发给前端
- `ping` → 心跳，忽略（收到后读超时自动重置）

**`/ws/long_cli_web` handler**：解析前端消息，按 type 路由：

- `long_cli_web_input` → 转发为 `long_cli_shell_input` 给 Agent
- `ping` → 心跳，忽略

## 数据编码

### 终端输出：base64 编码

Agent 的 pty 输出是原始字节流（含 ANSI 转义序列、UTF-8 多字节字符等），通过 WS 传输前做 base64 编码：

```go
// shell.go - readOutput
n, err := s.ptmx.Read(buf)
if n > 0 && s.onOutput != nil {
    // base64编码原始字节，保证WS传输安全
    s.onOutput(base64.StdEncoding.EncodeToString(buf[:n]))
}
```

前端收到后 base64 解码，写入 xterm.js 渲染：

```javascript
// long-cli.js - _onOutputMessage
const binary = atob(content);
const bytes = new Uint8Array(binary.length);
for (let i = 0; i < binary.length; i++) {
    bytes[i] = binary.charCodeAt(i);
}
const decoder = new TextDecoder();
const text = decoder.decode(bytes);
this._term.write(text);
```

### 终端输入：原始字符串

前端 xterm.js 的 `onData` 回调直接提供按键的原始字符串，通过 WS 发送，Agent 收到后直接写入 pty：

```go
// shell.go - WriteInput
func (s *Shell) WriteInput(input string) error {
    _, err := io.WriteString(s.ptmx, input)
    return err
}
```

不需要编码，输入是可打印字符 + 少量控制字符，JSON 可以安全传输。
