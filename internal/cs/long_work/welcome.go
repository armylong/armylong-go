package long_work

import longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"

// 工作列表-响应
type WorkListResponse struct {
	List []*longWorkModel.TbLongWork `json:"list"` // 工作列表
}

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

// 检查用户配置是否完成-请求
type CheckUserConfigRequest struct {
	WorkId int64 `json:"work_id" form:"work_id"` // 工作ID, 0表示全局引导
}

// 检查用户配置是否完成-响应
type CheckUserConfigResponse struct {
	Configured        int `json:"configured"`          // 是否全部配置完成 0:无需配置 1: 已配置 2: 未配置
	LongCliConfigured int `json:"long_cli_configured"` // long-cli是否配置完成
	FeishuConfigured  int `json:"feishu_configured"`   // 飞书是否配置完成
	GithubConfigured  int `json:"github_configured"`   // github是否配置完成
}
