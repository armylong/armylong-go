package init

type InitRequest struct{}

type InitResponse struct {
	User     *UserInfo     `json:"user"`
	PpzUser  *PpzUserInfo  `json:"ppz_user"`
}

type UserInfo struct {
	Uid       int64  `json:"uid"`
	Account   string `json:"account"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Status    int    `json:"status"`
}

type PpzUserInfo struct {
	CarCount     int `json:"car_count"`
	Status       int `json:"status"`
	DriverStatus int `json:"driver_status"`
}
