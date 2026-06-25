package config

// WebSocket推送消息类型常量
// 业务层通过 libWs.NewMessage(TypeXxx, data) 构造消息，调用 ws.GetManager("long_cli").PushToUsers(uids, msg) 推送

// 服务端 → Agent
const (
	WsTypeLongCliCommand = "long_cli_command" // 下发命令给Agent执行
	WsTypeLongCliUpdate  = "long_cli_update"  // 通知Agent更新
)

// Agent → 服务端
const (
	WsTypeLongCliRegister = "long_cli_register" // Agent上线注册，上报系统信息+版本号
	WsTypeLongCliOutput   = "long_cli_output"   // 命令执行实时输出
	WsTypeLongCliResult   = "long_cli_result"   // 命令执行结果（exit_code + 完整输出）
)

// 服务端 → 前端
const (
	WsTypeLongCliStatus = "long_cli_status" // Agent状态变更（在线/离线/更新中）
)
