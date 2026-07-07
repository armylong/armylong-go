package wsconfig

// WebSocket消息类型常量
// 路由方式：根据 msg.To 字段路由，不再按 msg.Type 逐个判断
// 业务层通过 libWs.NewMessage(from, to, TypeXxx, data) 构造消息

// LongCliCDNBaseURL Agent二进制CDN基础路径 (没有部署静态服务器的时候, localhost就相当于用当前服务器的静态文件目录)
var LongCliCDNBaseURL = "http://localhost/static/long-cli/_index/assets/shell/"

const (
	// 发送或接收角色
	MsgRoleWeb    = "web"
	MsgRoleAgent  = "agent"
	MsgRoleServer = "server"
)

const (
	AgentStatusOnline   = "online"
	AgentStatusOffline  = "offline"
	AgentStatusUpdating = "updating"
)

// long-cli ws消息类型常量
const (
	WsTypeLongCliCommand       = "long_cli_command"        // 一次性执行命令，返回output+result（含退出码）
	WsTypeLongCliCommandResult = "long_cli_command_result" // 一次性命令执行结果（exit_code + 完整输出）

	WsTypeLongCliShellInput  = "long_cli_shell_input"  // 终端原始按键输入，写入pty
	WsTypeLongCliShellOutput = "long_cli_shell_output" // 终端原始输出（pty输出流）
	WsTypeLongCliShellResize = "long_cli_shell_resize" // 终端窗口大小变更

	WsTypeLongCliUpdate    = "long_cli_update"    // 通知Agent更新
	WsTypeLongCliUninstall = "long_cli_uninstall" // 通知Agent卸载
	WsTypeLongCliStatus    = "long_cli_status"    // Agent状态变更（在线/离线/更新中）
)
