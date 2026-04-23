// Package user_management 提供用户管理相关的请求/响应结构体
// 用于控制器(Controller)和业务层(Business)之间的数据传输
package user_management

// UserInfo 用户信息结构体
// 用于返回给前端的用户数据，不包含敏感信息（如密码）
type UserInfo struct {
	// Uid 用户ID
	Uid      int64  `json:"uid"`
	// Account 账号
	Account  string `json:"account"`
	// Name 姓名/昵称
	Name     string `json:"name"`
	// Email 邮箱
	Email    string `json:"email"`
	// Phone 手机号
	Phone    string `json:"phone"`
	// Status 状态: 1-正常 0-禁用
	Status   int    `json:"status"`
	// IsAdmin 是否是管理员
	IsAdmin  bool   `json:"is_admin"`
}

// StatsRequest 获取统计数据的请求参数
// 该接口不需要参数
type StatsRequest struct {
}

// StatsResponse 获取统计数据的响应
type StatsResponse struct {
	// TotalUsers 总用户数
	TotalUsers  int64 `json:"total_users"`
	// AdminUsers 管理员用户数
	AdminUsers  int64 `json:"admin_users"`
}

// UserListRequest 获取用户列表的请求参数
type UserListRequest struct {
	// Page 页码，从1开始
	Page     int `json:"page" form:"page"`
	// PageSize 每页条数
	PageSize int `json:"page_size" form:"page_size"`
}

// UserListResponse 获取用户列表的响应
type UserListResponse struct {
	// Users 用户列表
	Users    []*UserInfo `json:"users"`
	// Total 总记录数
	Total    int64       `json:"total"`
	// Page 当前页码
	Page     int         `json:"page"`
	// PageSize 每页条数
	PageSize int         `json:"page_size"`
}

// UpdateStatusRequest 更新用户状态的请求参数
// 用于封禁/解封用户
type UpdateStatusRequest struct {
	// Uid 用户ID
	Uid    int64 `json:"uid" form:"uid"`
	// Status 状态: 1-解封 0-封禁
	Status int   `json:"status" form:"status"`
}

// UpdateStatusResponse 更新用户状态的响应
type UpdateStatusResponse struct {
	// Success 是否成功
	Success bool   `json:"success"`
	// Message 消息提示
	Message string `json:"message"`
}

// KickoffRequest 踢用户下线的请求参数
type KickoffRequest struct {
	// Uid 用户ID
	Uid        int64  `json:"uid" form:"uid"`
	// DeviceType 设备类型，为空则踢所有设备
	// 可选值: pc/mobile/tablet/mini
	DeviceType string `json:"device_type" form:"device_type"`
}

// KickoffResponse 踢用户下线的响应
type KickoffResponse struct {
	// Success 是否成功
	Success bool   `json:"success"`
	// Message 消息提示
	Message string `json:"message"`
}

// UpdatePasswordRequest 修改用户密码的请求参数
type UpdatePasswordRequest struct {
	// Uid 用户ID
	Uid         int64  `json:"uid" form:"uid"`
	// NewPassword 新密码（明文，后端会自动加密）
	NewPassword string `json:"new_password" form:"new_password"`
}

// UpdatePasswordResponse 修改用户密码的响应
type UpdatePasswordResponse struct {
	// Success 是否成功
	Success bool   `json:"success"`
	// Message 消息提示
	Message string `json:"message"`
}

// UpdateAdminRequest 设置/取消管理员的请求参数
type UpdateAdminRequest struct {
	// Uid 用户ID
	Uid     int64 `json:"uid" form:"uid"`
	// IsAdmin true-设置为管理员 false-取消管理员
	IsAdmin bool  `json:"is_admin" form:"is_admin"`
}

// UpdateAdminResponse 设置/取消管理员的响应
type UpdateAdminResponse struct {
	// Success 是否成功
	Success bool   `json:"success"`
	// Message 消息提示
	Message string `json:"message"`
}
