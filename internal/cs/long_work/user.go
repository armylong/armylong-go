package long_work

import (
	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
	userModel "github.com/armylong/armylong-go/internal/model/user"
	websocketregistry "github.com/armylong/armylong-go/internal/websocket_registry"
)

// 封禁/解封用户-请求
type BanUserRequest struct {
	Uid int64 `json:"uid" form:"uid"` // 目标用户ID
	Ban int   `json:"ban" form:"ban"` // 是否封禁
}

// 封禁/解封用户-响应
type BanUserResponse struct {
}

// 用户列表-请求
type UserListRequest struct {
	Page  int `json:"page" form:"page"`   // 页码
	Limit int `json:"limit" form:"limit"` // 每页数量
}

// 用户列表-响应
type UserListResponse struct {
	List  []*WorkUserDetail `json:"list" form:"list"`   // 用户列表
	Total int64             `json:"total" form:"total"` // 总用户数
}

// 工作用户详情-请求
type WorkUserDetail struct {
	WorkUser *longWorkModel.TbLongWorkUser `json:"work_user"` // 工作用户详情
	User     *userModel.TbUser             `json:"user"`      // 用户详情
	Agent    *websocketregistry.AgentInfo  `json:"agent"`     // agent详情
}
