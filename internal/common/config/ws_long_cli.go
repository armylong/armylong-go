package config

// WebSocket消息类型常量
// 路由方式：根据 msg.To 字段路由，不再按 msg.Type 逐个判断
// 业务层通过 libWs.NewMessage(from, to, TypeXxx, data) 构造消息

// 服务端 → Agent
const (
	WsTypeLongCliCommand    = "long_cli_command"     // 一次性执行命令，返回output+result（含退出码）
	WsTypeLongCliShellInput = "long_cli_shell_input" // 终端原始按键输入，写入pty
	WsTypeLongCliResize     = "long_cli_resize"      // 终端窗口大小变更
	WsTypeLongCliUpdate     = "long_cli_update"      // 通知Agent更新
)

// Agent → 前端
const (
	WsTypeLongCliOutput = "long_cli_output" // 终端原始输出（pty输出流）
	WsTypeLongCliResult = "long_cli_result" // 一次性命令执行结果（exit_code + 完整输出）
)

// 服务端 → 前端
const (
	WsTypeLongCliStatus = "long_cli_status" // Agent状态变更（在线/离线/更新中）
)

// LongCliCDNBaseURL Agent二进制CDN基础路径
var LongCliCDNBaseURL = "http://localhost/static/long-cli/_index/assets/shell/"
