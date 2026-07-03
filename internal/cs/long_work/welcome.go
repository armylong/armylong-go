package long_work

// 检查封禁状态-请求
type CheckBanStatusRequest struct {
	Os        string `json:"os" form:"os"`                 // 操作系统（CLI设备信息）
	MachineId string `json:"machine_id" form:"machine_id"` // 设备ID（CLI设备信息）
}

// 检查封禁状态-响应
type CheckBanStatusResponse struct {
	Banned  bool   `json:"banned" form:"banned"`   // 是否被封禁
	Reason  string `json:"reason" form:"reason"`   // 封禁原因
	Os      string `json:"os" form:"os"`           // 操作系统
	Machine string `json:"machine" form:"machine"` // 设备ID
}
