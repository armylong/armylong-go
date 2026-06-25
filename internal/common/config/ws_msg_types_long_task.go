package config

// WebSocket推送消息类型常量
// 业务层通过 libWs.NewMessage(TypeXxx, data) 构造消息，调用 ws.GetManager([ws.Register注册的业务名]).PushToUsers(uids, msg) 推送

// 服务端 → Agent
const (
	WsTypeLongTaskCommand = "long_task_command" // 下发命令给Agent执行
	WsTypeLongTaskUpdate  = "long_task_update"  // 通知Agent更新
)

// Agent → 服务端
const (
	WsTypeLongTaskRegister = "long_task_register" // Agent上线注册，上报系统信息+版本号
	WsTypeLongTaskOutput   = "long_task_output"   // 命令执行实时输出
	WsTypeLongTaskResult   = "long_task_result"   // 命令执行结果（exit_code + 完整输出）
)

// 服务端 → 前端
const (
	WsTypeLongTaskStatus = "long_task_status" // Agent状态变更（在线/离线/更新中）
)
