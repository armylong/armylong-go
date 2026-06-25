# long-cli Agent

龙的 CLI 客户端，连接服务端 WebSocket，提供远程终端交互和命令执行能力。

## 编译

```bash
go build -o long-cli ./cmd/long_cli_agent/
```

## 运行

```bash
long-cli -server localhost:8080 -token xxx
```

## 参数

| 参数 | 必填 | 说明 |
|------|------|------|
| -server | 是 | 服务端地址 |
| -token | 是 | 认证 Token |

## 版本号

版本号定义在 `internal/common/config/ws_long_cli.go`，Agent 和服务端共用同一份代码：

```go
var longCliVersions = []LongCliVersion{
    {"0.0.1", "初始版本，基础命令执行"},
}
```

新增版本往数组头部添加，`[0]` 为最新版本。不需要 `-ldflags` 注入。

## 功能

- 连接服务端 WS，连接即注册（os/arch/version 通过 query 参数传入）
- 延迟启动 shell：收到前端第一条输入时才启动，确保前端已准备好接收 prompt
- 启动持久 shell（pty + 用户默认 shell -i），支持 alias、Tab 补齐、Ctrl+C
- 支持两种命令执行模式：
  - **交互式终端模式**：前端 xterm.js 按键写入 pty，实时输出（base64编码）
  - **一次性命令模式**：bash -c 执行，返回退出码和完整输出
- 心跳保活：每 30s 发送 ping，防止服务端读超时断开
- 指数退避自动重连（1s → 2s → 4s → ... → 30s 封顶）
- 收到更新通知后优雅退出（exit code 42），由 Bootstrap Shell 处理更新重启

## 目录结构

```
cmd/long_cli_agent/
├── main.go       # 入口：解析参数 + 注册handler + 启动
├── agent.go      # 核心：WS连接 + 指数退避重连 + 消息路由 + 发送方法 + shell管理 + 心跳
├── command.go    # 命令：一次性命令执行 + 终端按键输入处理 + 退出码常量
└── shell.go      # Shell：持久 pty shell 管理（创建/写入/关闭/自动重启/base64编码输出）
```

## 退出码

| 退出码 | 含义 |
|--------|------|
| 0 | 正常退出 |
| 42 | 需要更新（Bootstrap 拉取新版本后重启） |
| 43 | 需要重启（Bootstrap 直接重启） |
