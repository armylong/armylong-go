package user

import (
	"github.com/armylong/armylong-go/internal/model/user"
)

type LoginRequest struct {
	Account    string `json:"account" form:"account"`
	Password   string `json:"password" form:"password"`
	DeviceType string `json:"device_type" form:"device_type"`
}

type RegisterRequest struct {
	Account  string `json:"account" form:"account"`
	Password string `json:"password" form:"password"`
	Name     string `json:"name" form:"name"`
	Email    string `json:"email" form:"email"`
	Phone    string `json:"phone" form:"phone"`
}

type LoginResponse struct {
	Token string       `json:"token"`
	User  *user.TbUser `json:"user"`
}

type KickoffRequest struct {
	Uid        int64  `json:"uid" form:"uid"`
	DeviceType string `json:"device_type" form:"device_type"`
}

type ChangePasswordRequest struct {
	OldPassword     string `json:"old_password" form:"old_password"`
	NewPassword     string `json:"new_password" form:"new_password"`
	ConfirmPassword string `json:"confirm_password" form:"confirm_password"`
}

type StatsRequest struct{}

type StatsResponse struct {
	TotalUsers int64 `json:"total_users"`
	AdminUsers int64 `json:"admin_users"`
}

type UserListRequest struct {
	Page     int `json:"page" form:"page"`
	PageSize int `json:"page_size" form:"page_size"`
}

type UserInfo struct {
	Uid        int64  `json:"uid"`
	Account    string `json:"account"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Status     int    `json:"status"`
	Permission int    `json:"permission"`
}

type UserListResponse struct {
	Users    []*UserInfo `json:"users"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

type UpdateStatusRequest struct {
	Uid    int64 `json:"uid" form:"uid"`
	Status int   `json:"status" form:"status"`
}

type UpdatePasswordRequest struct {
	Uid         int64  `json:"uid" form:"uid"`
	NewPassword string `json:"new_password" form:"new_password"`
}

type UpdateAdminRequest struct {
	Uid     int64 `json:"uid" form:"uid"`
	IsAdmin bool  `json:"is_admin" form:"is_admin"`
}
