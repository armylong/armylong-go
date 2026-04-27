package user_management

import (
	"context"
	"errors"

	"github.com/armylong/armylong-go/internal/business/auth"
	userManagement "github.com/armylong/armylong-go/internal/cs/user_management"
	"github.com/armylong/armylong-go/internal/model/user"
	"golang.org/x/crypto/bcrypt"
)

type userManagementBusiness struct{}

var UserManagementBusiness = &userManagementBusiness{}

func (b *userManagementBusiness) Stats(ctx context.Context, req *userManagement.StatsRequest) (*userManagement.StatsResponse, error) {
	totalUsers, err := user.TbUserModel.Count()
	if err != nil {
		return nil, errors.New("获取用户总数失败")
	}

	adminUsers, err := user.TbAdminUserModel.CountAdmins()
	if err != nil {
		return nil, errors.New("获取管理员数量失败")
	}

	return &userManagement.StatsResponse{
		TotalUsers: totalUsers,
		AdminUsers: adminUsers,
	}, nil
}

func (b *userManagementBusiness) UserList(ctx context.Context, req *userManagement.UserListRequest) (*userManagement.UserListResponse, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	offset := (req.Page - 1) * req.PageSize

	users, err := user.TbUserModel.List(req.PageSize, offset)
	if err != nil {
		return nil, errors.New("获取用户列表失败")
	}

	total, err := user.TbUserModel.Count()
	if err != nil {
		return nil, errors.New("获取用户总数失败")
	}

	adminUids, err := user.TbAdminUserModel.ListAdminUids()
	if err != nil {
		adminUids = []int64{}
	}

	adminUidMap := make(map[int64]bool)
	for _, uid := range adminUids {
		adminUidMap[uid] = true
	}

	userList := make([]*userManagement.UserInfo, len(users))
	for i, u := range users {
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

func (b *userManagementBusiness) UpdateStatus(ctx context.Context, req *userManagement.UpdateStatusRequest) error {
	if req.Uid == 0 {
		return errors.New("用户ID不能为空")
	}

	u, err := user.TbUserModel.GetByUid(req.Uid)
	if err != nil || u == nil {
		return errors.New("用户不存在")
	}

	u.Status = req.Status
	err = user.TbUserModel.Update(u)
	if err != nil {
		return errors.New("更新状态失败: " + err.Error())
	}

	if req.Status == 0 {
		_ = auth.Kickoff(req.Uid, "")
	}

	return nil
}

func (b *userManagementBusiness) Kickoff(ctx context.Context, req *userManagement.KickoffRequest) error {
	if req.Uid == 0 {
		return errors.New("用户ID不能为空")
	}

	err := auth.Kickoff(req.Uid, req.DeviceType)
	if err != nil {
		return errors.New("踢下线失败: " + err.Error())
	}

	return nil
}

func (b *userManagementBusiness) UpdatePassword(ctx context.Context, req *userManagement.UpdatePasswordRequest) error {
	if req.Uid == 0 {
		return errors.New("用户ID不能为空")
	}

	if req.NewPassword == "" {
		return errors.New("新密码不能为空")
	}

	u, err := user.TbUserModel.GetByUid(req.Uid)
	if err != nil || u == nil {
		return errors.New("用户不存在")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("密码加密失败")
	}

	u.Password = string(hashedPassword)
	err = user.TbUserModel.Update(u)
	if err != nil {
		return errors.New("更新密码失败: " + err.Error())
	}

	return nil
}

func (b *userManagementBusiness) UpdateAdmin(ctx context.Context, req *userManagement.UpdateAdminRequest) error {
	if req.Uid == 0 {
		return errors.New("用户ID不能为空")
	}

	u, err := user.TbUserModel.GetByUid(req.Uid)
	if err != nil || u == nil {
		return errors.New("用户不存在")
	}

	err = user.TbAdminUserModel.SetAdmin(req.Uid, req.IsAdmin)
	if err != nil {
		return errors.New("更新管理员状态失败: " + err.Error())
	}

	return nil
}
