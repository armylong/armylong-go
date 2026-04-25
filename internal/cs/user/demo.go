package user

import (
	userModel "github.com/armylong/armylong-go/internal/model/user"
)

type DemoMessage struct {
	Message string `json:"message"`
}

// GetUserInfoRequest 获取用户信息请求参数
type GetUserInfoRequest struct{}

// GetUserInfoResponse 获取用户信息响应
type GetUserInfoResponse struct {
	User              *userModel.TbUser `json:"user"`
	IsCertifiedDriver bool              `json:"is_certified_driver"` // 是否为认证司机
}

// UpdateUserInfoRequest 更新用户信息请求参数
type UpdateUserInfoRequest struct {
	Name  string `json:"name" form:"name"`   // 昵称/姓名
	Email string `json:"email" form:"email"` // 邮箱
	Phone string `json:"phone" form:"phone"` // 手机号
}

// UpdateUserInfoResponse 更新用户信息响应
type UpdateUserInfoResponse struct {
	Success bool              `json:"success"` // 是否成功
	Message string            `json:"message"` // 消息提示
	User    *userModel.TbUser `json:"user"`    // 更新后的用户信息
}
