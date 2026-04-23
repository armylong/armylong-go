// Package user_management 提供用户管理相关的业务逻辑
// 包括用户列表查询、封禁/解封、踢下线、修改密码、设置/取消管理员等功能
package user_management

import (
	"context"
	"errors"

	"github.com/armylong/armylong-go/internal/business/auth"
	userManagement "github.com/armylong/armylong-go/internal/cs/user_management"
	"github.com/armylong/armylong-go/internal/model/user"
	"golang.org/x/crypto/bcrypt"
)

// userManagementBusiness 用户管理业务结构
type userManagementBusiness struct{}

// UserManagementBusiness 用户管理业务单例
var UserManagementBusiness = &userManagementBusiness{}

// Stats 获取用户统计数据
// 返回总用户数和管理员用户数
func (b *userManagementBusiness) Stats(ctx context.Context, req *userManagement.StatsRequest) (*userManagement.StatsResponse, error) {
	// 获取总用户数
	totalUsers, err := user.TbUserModel.Count()
	if err != nil {
		return nil, errors.New("获取用户总数失败")
	}

	// 获取管理员用户数
	adminUsers, err := user.TbAdminUserModel.CountAdmins()
	if err != nil {
		return nil, errors.New("获取管理员数量失败")
	}

	return &userManagement.StatsResponse{
		TotalUsers: totalUsers,
		AdminUsers: adminUsers,
	}, nil
}

// UserList 分页获取用户列表
// 参数:
//   - req.Page: 页码，从1开始
//   - req.PageSize: 每页条数
// 返回:
//   - 用户列表，包含是否是管理员的标记
func (b *userManagementBusiness) UserList(ctx context.Context, req *userManagement.UserListRequest) (*userManagement.UserListResponse, error) {
	// 参数校验和默认值处理
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	// 计算偏移量
	offset := (req.Page - 1) * req.PageSize

	// 分页查询用户列表
	users, err := user.TbUserModel.List(req.PageSize, offset)
	if err != nil {
		return nil, errors.New("获取用户列表失败")
	}

	// 获取用户总数
	total, err := user.TbUserModel.Count()
	if err != nil {
		return nil, errors.New("获取用户总数失败")
	}

	// 获取所有管理员的UID列表
	adminUids, err := user.TbAdminUserModel.ListAdminUids()
	if err != nil {
		adminUids = []int64{}
	}

	// 构建管理员UID的Map，用于快速判断用户是否是管理员
	adminUidMap := make(map[int64]bool)
	for _, uid := range adminUids {
		adminUidMap[uid] = true
	}

	// 转换用户数据，清空密码并添加管理员标记
	userList := make([]*userManagement.UserInfo, len(users))
	for i, u := range users {
		// 清空密码，不返回给前端
		u.ClearPassword()
		userList[i] = &userManagement.UserInfo{
			Uid:     u.Uid,
			Account: u.Account,
			Name:    u.Name,
			Email:   u.Email,
			Phone:   u.Phone,
			Status:  u.Status,
			IsAdmin: adminUidMap[u.Uid],
		}
	}

	return &userManagement.UserListResponse{
		Users:    userList,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

// UpdateStatus 更新用户状态（封禁/解封）
// 参数:
//   - req.Uid: 用户ID
//   - req.Status: 状态 1-正常(解封) 0-禁用(封禁)
// 注意: 封禁用户时会自动踢该用户下线
func (b *userManagementBusiness) UpdateStatus(ctx context.Context, req *userManagement.UpdateStatusRequest) (*userManagement.UpdateStatusResponse, error) {
	// 参数校验
	if req.Uid == 0 {
		return &userManagement.UpdateStatusResponse{
			Success: false,
			Message: "用户ID不能为空",
		}, nil
	}

	// 查询用户是否存在
	u, err := user.TbUserModel.GetByUid(req.Uid)
	if err != nil || u == nil {
		return &userManagement.UpdateStatusResponse{
			Success: false,
			Message: "用户不存在",
		}, nil
	}

	// 更新用户状态
	u.Status = req.Status
	err = user.TbUserModel.Update(u)
	if err != nil {
		return &userManagement.UpdateStatusResponse{
			Success: false,
			Message: "更新状态失败: " + err.Error(),
		}, nil
	}

	// 如果是封禁用户（状态设为0），则踢该用户下线
	// 封禁后用户不应该还保持在线状态
	if req.Status == 0 {
		// 踢掉该用户的所有设备
		_ = auth.Kickoff(req.Uid, "")
	}

	// 构建返回消息
	var msg string
	if req.Status == 1 {
		msg = "解封成功"
	} else {
		msg = "封禁成功，已强制下线"
	}

	return &userManagement.UpdateStatusResponse{
		Success: true,
		Message: msg,
	}, nil
}

// Kickoff 踢用户下线
// 参数:
//   - req.Uid: 用户ID
//   - req.DeviceType: 设备类型，为空则踢所有设备
// 说明: 会删除该用户的所有登录Token，包括内存缓存和数据库记录
func (b *userManagementBusiness) Kickoff(ctx context.Context, req *userManagement.KickoffRequest) (*userManagement.KickoffResponse, error) {
	// 参数校验
	if req.Uid == 0 {
		return &userManagement.KickoffResponse{
			Success: false,
			Message: "用户ID不能为空",
		}, nil
	}

	// 调用踢下线业务逻辑
	err := auth.Kickoff(req.Uid, req.DeviceType)
	if err != nil {
		return &userManagement.KickoffResponse{
			Success: false,
			Message: "踢下线失败: " + err.Error(),
		}, nil
	}

	return &userManagement.KickoffResponse{
		Success: true,
		Message: "踢下线成功",
	}, nil
}

// UpdatePassword 修改用户密码
// 参数:
//   - req.Uid: 用户ID
//   - req.NewPassword: 新密码（明文，会自动加密）
// 说明: 密码使用bcrypt加密存储
func (b *userManagementBusiness) UpdatePassword(ctx context.Context, req *userManagement.UpdatePasswordRequest) (*userManagement.UpdatePasswordResponse, error) {
	// 参数校验
	if req.Uid == 0 {
		return &userManagement.UpdatePasswordResponse{
			Success: false,
			Message: "用户ID不能为空",
		}, nil
	}

	if req.NewPassword == "" {
		return &userManagement.UpdatePasswordResponse{
			Success: false,
			Message: "新密码不能为空",
		}, nil
	}

	// 查询用户是否存在
	u, err := user.TbUserModel.GetByUid(req.Uid)
	if err != nil || u == nil {
		return &userManagement.UpdatePasswordResponse{
			Success: false,
			Message: "用户不存在",
		}, nil
	}

	// 使用bcrypt加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return &userManagement.UpdatePasswordResponse{
			Success: false,
			Message: "密码加密失败",
		}, nil
	}

	// 更新用户密码
	u.Password = string(hashedPassword)
	err = user.TbUserModel.Update(u)
	if err != nil {
		return &userManagement.UpdatePasswordResponse{
			Success: false,
			Message: "更新密码失败: " + err.Error(),
		}, nil
	}

	return &userManagement.UpdatePasswordResponse{
		Success: true,
		Message: "密码修改成功",
	}, nil
}

// UpdateAdmin 设置/取消用户管理员权限
// 参数:
//   - req.Uid: 用户ID
//   - req.IsAdmin: true-设置为管理员 false-取消管理员
// 说明: 操作 tb_admin_user 表，设置或取消用户的管理员状态
func (b *userManagementBusiness) UpdateAdmin(ctx context.Context, req *userManagement.UpdateAdminRequest) (*userManagement.UpdateAdminResponse, error) {
	// 参数校验
	if req.Uid == 0 {
		return &userManagement.UpdateAdminResponse{
			Success: false,
			Message: "用户ID不能为空",
		}, nil
	}

	// 检查用户是否存在
	u, err := user.TbUserModel.GetByUid(req.Uid)
	if err != nil || u == nil {
		return &userManagement.UpdateAdminResponse{
			Success: false,
			Message: "用户不存在",
		}, nil
	}

	// 设置或取消管理员状态
	err = user.TbAdminUserModel.SetAdmin(req.Uid, req.IsAdmin)
	if err != nil {
		return &userManagement.UpdateAdminResponse{
			Success: false,
			Message: "更新管理员状态失败: " + err.Error(),
		}, nil
	}

	// 构建返回消息
	var msg string
	if req.IsAdmin {
		msg = "设置管理员成功"
	} else {
		msg = "取消管理员成功"
	}

	return &userManagement.UpdateAdminResponse{
		Success: true,
		Message: msg,
	}, nil
}
