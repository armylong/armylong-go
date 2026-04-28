package user

import "time"

type DemoMessage struct {
	Message string `json:"message"`
}

type GetUserInfoRequest struct{}

type GetUserInfoResponse struct {
	Uid       int64     `json:"uid"`
	Account   string    `json:"account"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Status    int       `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UpdateUserInfoRequest struct {
	Name  string `json:"name" form:"name"`
	Email string `json:"email" form:"email"`
	Phone string `json:"phone" form:"phone"`
}

type UpdateUserInfoResponse struct {
	Uid     int64  `json:"uid"`
	Account string `json:"account"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	Status  int    `json:"status"`
}
