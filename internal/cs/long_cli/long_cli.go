package long_cli

// ==================== 下发命令 ====================

// 下发命令-请求
type SendCommandRequest struct {
	Command string   `json:"command" form:"command"` // 命令名称
	Args    []string `json:"args" form:"args"`       // 命令参数
}

// 下发命令-响应
type SendCommandResponse struct {
	MsgId string `json:"msg_id"` // 消息ID，用于匹配output/result
}

// ==================== 通知更新 ====================

// 通知更新-请求
type SendUpdateRequest struct{}

// 通知更新-响应
type SendUpdateResponse struct{}

// ==================== 查询Agent状态 ====================

// 查询Agent状态-请求
type GetAgentStatusRequest struct{}

// 查询Agent状态-响应
type GetAgentStatusResponse struct {
	Online  bool   `json:"online"`  // 是否在线
	Os      string `json:"os"`      // 操作系统
	Arch    string `json:"arch"`    // 架构
	Version string `json:"version"` // 版本号
}
