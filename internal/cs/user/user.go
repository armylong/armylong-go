package user

import "time"

type DemoMessage struct {
	Message string `json:"message"`
}

// GetUserInfoRequest 获取用户信息请求参数
type GetUserInfoRequest struct{}

// GetUserInfoResponse 获取用户信息响应
type GetUserInfoResponse struct {
	Uid       int64     `json:"uid"`        // 用户ID
	Account   string    `json:"account"`    // 账号
	Name      string    `json:"name"`       // 用户名
	Email     string    `json:"email"`      // 邮箱
	Phone     string    `json:"phone"`      // 手机号
	Status    int       `json:"status"`     // 状态: 1-正常 0-禁用
	CreatedAt time.Time `json:"created_at"` // 创建时间
	UpdatedAt time.Time `json:"updated_at"` // 更新时间
}

// UpdateUserInfoRequest 更新用户信息请求参数
type UpdateUserInfoRequest struct {
	Name  string `json:"name" form:"name"`   // 昵称/姓名
	Email string `json:"email" form:"email"` // 邮箱
	Phone string `json:"phone" form:"phone"` // 手机号
}

// UpdateUserInfoResponse 更新用户信息响应
type UpdateUserInfoResponse struct {
	Uid     int64  `json:"uid"`     // 用户ID
	Account string `json:"account"` // 账号
	Name    string `json:"name"`    // 用户名
	Email   string `json:"email"`   // 邮箱
	Phone   string `json:"phone"`   // 手机号
	Status  int    `json:"status"`  // 状态: 1-正常 0-禁用
}
