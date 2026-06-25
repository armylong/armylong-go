package config

// WebSocket推送消息类型常量
// 业务层通过 libWs.NewMessage(TypeXxx, data) 构造消息，调用 ws.GetManager("long_cli").PushToUsers(uids, msg) 推送

// 服务端 → Agent
const (
	WsTypeLongCliCommand    = "long_cli_command"     // 一次性执行命令，返回output+result（含退出码）
	WsTypeLongCliShellInput = "long_cli_shell_input" // 终端原始按键输入，写入pty
	WsTypeLongCliResize     = "long_cli_resize"      // 终端窗口大小变更
	WsTypeLongCliUpdate     = "long_cli_update"      // 通知Agent更新
)

// Agent → 服务端
const (
	WsTypeLongCliOutput = "long_cli_output" // 终端原始输出（pty输出流）
	WsTypeLongCliResult = "long_cli_result" // 一次性命令执行结果（exit_code + 完整输出）
)

// 服务端 → 前端
const (
	WsTypeLongCliStatus = "long_cli_status" // Agent状态变更（在线/离线/更新中）
)

// 前端 → 服务端
const (
	WsTypeLongCliWebInput = "long_cli_web_input" // 前端终端按键输入，服务端转发给Agent
)

// LongCliVersion 版本记录结构体
type LongCliVersion struct {
	Version string // 版本号
	Desc    string // 版本描述
}

// longCliVersions 版本历史，新增版本往头部添加，[0]为最新版本
var longCliVersions = []LongCliVersion{
	{"0.0.1", "初始版本，基础命令执行"},
}

// LongCliLatestVersion 获取最新版本号
func LongCliLatestVersion() string {
	return longCliVersions[0].Version
}
