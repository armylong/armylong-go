// Package user_management 提供用户管理相关的控制器
// 处理HTTP请求，调用业务层逻辑，返回响应数据
// 路由路径: /user_management/*
// 需要登录认证
package user_management

import (
	"context"

	userManagementBiz "github.com/armylong/armylong-go/internal/business/user_management"
	userManagement "github.com/armylong/armylong-go/internal/cs/user_management"
)

// UserManagementController 用户管理控制器
// 封装了用户管理相关的所有HTTP接口处理
// 使用 longgin 框架自动注册路由，方法名以 Action 开头
type UserManagementController struct{}

// ActionStats 获取用户统计数据
// 路由: POST /user_management/stats
// 返回总用户数和管理员用户数
func (c *UserManagementController) ActionStats(ctx context.Context, req *userManagement.StatsRequest) (*userManagement.StatsResponse, error) {
	return userManagementBiz.UserManagementBusiness.Stats(ctx, req)
}

// ActionUserList 分页获取用户列表
// 路由: POST /user_management/userList
// 参数: page-页码, page_size-每页条数
// 返回用户列表，包含是否是管理员的标记
func (c *UserManagementController) ActionUserList(ctx context.Context, req *userManagement.UserListRequest) (*userManagement.UserListResponse, error) {
	return userManagementBiz.UserManagementBusiness.UserList(ctx, req)
}

// ActionUpdateStatus 更新用户状态（封禁/解封）
// 路由: POST /user_management/updateStatus
// 参数: uid-用户ID, status-状态(1-解封 0-封禁)
// 注意: 封禁用户时会自动踢该用户下线
func (c *UserManagementController) ActionUpdateStatus(ctx context.Context, req *userManagement.UpdateStatusRequest) (*userManagement.UpdateStatusResponse, error) {
	return userManagementBiz.UserManagementBusiness.UpdateStatus(ctx, req)
}

// ActionKickoff 踢用户下线
// 路由: POST /user_management/kickoff
// 参数: uid-用户ID, device_type-设备类型(为空则踢所有设备)
// 说明: 会删除该用户的所有登录Token，包括内存缓存和数据库记录
func (c *UserManagementController) ActionKickoff(ctx context.Context, req *userManagement.KickoffRequest) (*userManagement.KickoffResponse, error) {
	return userManagementBiz.UserManagementBusiness.Kickoff(ctx, req)
}

// ActionUpdatePassword 修改用户密码
// 路由: POST /user_management/updatePassword
// 参数: uid-用户ID, new_password-新密码(明文)
// 说明: 密码会使用bcrypt加密存储
func (c *UserManagementController) ActionUpdatePassword(ctx context.Context, req *userManagement.UpdatePasswordRequest) (*userManagement.UpdatePasswordResponse, error) {
	return userManagementBiz.UserManagementBusiness.UpdatePassword(ctx, req)
}

// ActionUpdateAdmin 设置/取消用户管理员权限
// 路由: POST /user_management/updateAdmin
// 参数: uid-用户ID, is_admin-true设置为管理员 false取消管理员
// 说明: 操作 tb_admin_user 表
func (c *UserManagementController) ActionUpdateAdmin(ctx context.Context, req *userManagement.UpdateAdminRequest) (*userManagement.UpdateAdminResponse, error) {
	return userManagementBiz.UserManagementBusiness.UpdateAdmin(ctx, req)
}
