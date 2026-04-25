// Package user 提供用户相关的Controller
// 包括获取用户信息、更新用户信息、修改密码等功能
// 路由路径: /user/*
// 需要登录认证
package user

import (
	"context"

	authBiz "github.com/armylong/armylong-go/internal/business/auth"
	"github.com/armylong/armylong-go/internal/common/auth"
	userCs "github.com/armylong/armylong-go/internal/cs/user"
	ppzModel "github.com/armylong/armylong-go/internal/model/ppz"
	"github.com/armylong/armylong-go/internal/model/user"
)

// UserController 用户控制器
type UserController struct{}

// ActionGetUserInfo 获取当前登录用户的信息
// 路由: POST /user/getUserInfo
// 说明: 需要登录认证
func (c *UserController) ActionGetUserInfo(ctx context.Context, req *userCs.GetUserInfoRequest) (*userCs.GetUserInfoResponse, error) {
	uid := auth.LoginUid(ctx)
	if uid == 0 {
		return nil, nil
	}

	u, err := user.TbUserModel.GetByUid(uid)
	if err != nil || u == nil {
		return nil, nil
	}

	u.ClearPassword()

	isCertifiedDriver, _ := ppzModel.TbPpzCarsModel.HasApprovedCar(uid)

	return &userCs.GetUserInfoResponse{
		User:              u,
		IsCertifiedDriver: isCertifiedDriver,
	}, nil
}

// ActionUpdateUserInfo 更新当前登录用户的信息
// 路由: POST /user/updateUserInfo
// 说明: 需要登录认证，支持更新昵称、邮箱、手机号
func (c *UserController) ActionUpdateUserInfo(ctx context.Context, req *userCs.UpdateUserInfoRequest) (*userCs.UpdateUserInfoResponse, error) {
	uid := auth.LoginUid(ctx)
	if uid == 0 {
		return &userCs.UpdateUserInfoResponse{
			Success: false,
			Message: "请先登录",
		}, nil
	}

	u, err := user.TbUserModel.GetByUid(uid)
	if err != nil || u == nil {
		return &userCs.UpdateUserInfoResponse{
			Success: false,
			Message: "用户不存在",
		}, nil
	}

	if req.Name != "" {
		u.Name = req.Name
	}
	if req.Email != "" {
		u.Email = req.Email
	}
	if req.Phone != "" {
		u.Phone = req.Phone
	}

	err = user.TbUserModel.Update(u)
	if err != nil {
		return &userCs.UpdateUserInfoResponse{
			Success: false,
			Message: "更新失败: " + err.Error(),
		}, nil
	}

	u.ClearPassword()

	return &userCs.UpdateUserInfoResponse{
		Success: true,
		Message: "更新成功",
		User:    u,
	}, nil
}

// ActionChangePassword 用户修改密码
// 路由: POST /user/changePassword
// 说明: 需要登录认证，验证旧密码后修改为新密码
// 修改成功后会踢掉所有设备的登录状态
func (c *UserController) ActionChangePassword(ctx context.Context, req *authBiz.ChangePasswordRequest) (*authBiz.ChangePasswordResponse, error) {
	uid := auth.LoginUid(ctx)
	if uid == 0 {
		return &authBiz.ChangePasswordResponse{
			Success: false,
			Message: "请先登录",
		}, nil
	}

	err := authBiz.ChangePassword(uid, req)
	if err != nil {
		return &authBiz.ChangePasswordResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &authBiz.ChangePasswordResponse{
		Success: true,
		Message: "密码修改成功，请重新登录",
	}, nil
}
