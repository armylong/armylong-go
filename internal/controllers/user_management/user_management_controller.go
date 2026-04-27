package user_management

import (
	"context"

	userManagementBiz "github.com/armylong/armylong-go/internal/business/user_management"
	userManagement "github.com/armylong/armylong-go/internal/cs/user_management"
)

type UserManagementController struct{}

func (c *UserManagementController) ActionStats(ctx context.Context, req *userManagement.StatsRequest) (*userManagement.StatsResponse, error) {
	return userManagementBiz.UserManagementBusiness.Stats(ctx, req)
}

func (c *UserManagementController) ActionUserList(ctx context.Context, req *userManagement.UserListRequest) (*userManagement.UserListResponse, error) {
	return userManagementBiz.UserManagementBusiness.UserList(ctx, req)
}

func (c *UserManagementController) ActionUpdateStatus(ctx context.Context, req *userManagement.UpdateStatusRequest) error {
	return userManagementBiz.UserManagementBusiness.UpdateStatus(ctx, req)
}

func (c *UserManagementController) ActionKickoff(ctx context.Context, req *userManagement.KickoffRequest) error {
	return userManagementBiz.UserManagementBusiness.Kickoff(ctx, req)
}

func (c *UserManagementController) ActionUpdatePassword(ctx context.Context, req *userManagement.UpdatePasswordRequest) error {
	return userManagementBiz.UserManagementBusiness.UpdatePassword(ctx, req)
}

func (c *UserManagementController) ActionUpdateAdmin(ctx context.Context, req *userManagement.UpdateAdminRequest) error {
	return userManagementBiz.UserManagementBusiness.UpdateAdmin(ctx, req)
}
