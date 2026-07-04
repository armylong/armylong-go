package long_work

import longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"

// 工作列表-请求
type AdminWorkListRequest struct {
	Page  int `json:"page" form:"page"`   // 页码
	Limit int `json:"limit" form:"limit"` // 每页数量
}

// 工作列表-响应
type AdminWorkListResponse struct {
	List  []*longWorkModel.TbLongWork `json:"list" form:"list"`   // 工作列表
	Total int64                       `json:"total" form:"total"` // 总工作数
}

// 新建/更新工作-请求
type SaveWorkRequest struct {
	Work longWorkModel.TbLongWork `json:"work" form:"work"` // 工作
}
