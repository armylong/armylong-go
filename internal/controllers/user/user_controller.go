package user

import (
	"context"
	"errors"

	userBiz "github.com/armylong/armylong-go/internal/business/user"
	"github.com/armylong/armylong-go/internal/middlewares"
	userCs "github.com/armylong/armylong-go/internal/cs/user"
	"github.com/armylong/armylong-go/internal/model/user"
	"github.com/gin-gonic/gin"
)

type AuthController struct{}

func (c *AuthController) ActionRegister(ctx *gin.Context, req *userBiz.RegisterRequest) (*userBiz.LoginResponse, error) {
	return userBiz.Register(req)
}

func (c *AuthController) ActionLogin(ctx *gin.Context, req *userBiz.LoginRequest) (*userBiz.LoginResponse, error) {
	return userBiz.Login(req)
}

func (c *AuthController) ActionLogout(ctx *gin.Context) error {
	token := middlewares.GetLoginToken(ctx)
	return userBiz.Logout(token)
}

func (c *AuthController) ActionKickoff(ctx *gin.Context, req *userBiz.KickoffRequest) error {
	return userBiz.Kickoff(req.Uid, req.DeviceType)
}

type UserController struct{}

func (c *UserController) ActionGetUserInfo(ctx context.Context, req *userCs.GetUserInfoRequest) (*userCs.GetUserInfoResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	if uid == 0 {
		return nil, errors.New("请先登录")
	}

	u, err := user.TbUserModel.GetByUid(uid)
	if err != nil || u == nil {
		return nil, errors.New("用户不存在")
	}

	u.ClearPassword()

	return &userCs.GetUserInfoResponse{
		Uid:       u.Uid,
		Account:   u.Account,
		Name:      u.Name,
		Email:     u.Email,
		Phone:     u.Phone,
		Status:    u.Status,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}, nil
}

func (c *UserController) ActionUpdateUserInfo(ctx context.Context, req *userCs.UpdateUserInfoRequest) (*userCs.UpdateUserInfoResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	if uid == 0 {
		return nil, errors.New("请先登录")
	}

	u, err := user.TbUserModel.GetByUid(uid)
	if err != nil || u == nil {
		return nil, errors.New("用户不存在")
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
		return nil, errors.New("更新失败: " + err.Error())
	}

	u.ClearPassword()

	return &userCs.UpdateUserInfoResponse{
		Uid:     u.Uid,
		Account: u.Account,
		Name:    u.Name,
		Email:   u.Email,
		Phone:   u.Phone,
		Status:  u.Status,
	}, nil
}

func (c *UserController) ActionChangePassword(ctx context.Context, req *userBiz.ChangePasswordRequest) error {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	if uid == 0 {
		return errors.New("请先登录")
	}

	return userBiz.ChangePassword(uid, req)
}

type UserManagementController struct{}

func (c *UserManagementController) ActionStats(ctx context.Context, req *userBiz.StatsRequest) (*userBiz.StatsResponse, error) {
	return userBiz.UserBusiness.Stats(ctx, req)
}

func (c *UserManagementController) ActionUserList(ctx context.Context, req *userBiz.UserListRequest) (*userBiz.UserListResponse, error) {
	return userBiz.UserBusiness.UserList(ctx, req)
}

func (c *UserManagementController) ActionUpdateStatus(ctx context.Context, req *userBiz.UpdateStatusRequest) error {
	return userBiz.UserBusiness.UpdateStatus(ctx, req)
}

func (c *UserManagementController) ActionKickoff(ctx context.Context, req *userBiz.KickoffRequest) error {
	return userBiz.UserBusiness.KickoffUser(ctx, req)
}

func (c *UserManagementController) ActionUpdatePassword(ctx context.Context, req *userBiz.UpdatePasswordRequest) error {
	return userBiz.UserBusiness.UpdatePassword(ctx, req)
}

func (c *UserManagementController) ActionUpdateAdmin(ctx context.Context, req *userBiz.UpdateAdminRequest) error {
	return userBiz.UserBusiness.UpdateAdmin(ctx, req)
}
