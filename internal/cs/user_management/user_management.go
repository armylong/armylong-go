package user_management

type UserInfo struct {
	Uid     int64  `json:"uid"`
	Account string `json:"account"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	Status  int    `json:"status"`
	IsAdmin bool   `json:"is_admin"`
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

type KickoffRequest struct {
	Uid        int64  `json:"uid" form:"uid"`
	DeviceType string `json:"device_type" form:"device_type"`
}

type UpdatePasswordRequest struct {
	Uid         int64  `json:"uid" form:"uid"`
	NewPassword string `json:"new_password" form:"new_password"`
}

type UpdateAdminRequest struct {
	Uid     int64 `json:"uid" form:"uid"`
	IsAdmin bool  `json:"is_admin" form:"is_admin"`
}
