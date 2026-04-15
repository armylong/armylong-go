package settings

type AppItem struct {
	Name  string  `json:"name"`
	About string  `json:"about"`
	X     float64 `json:"x,omitempty"`
	Y     float64 `json:"y,omitempty"`
}

type AppList struct {
	AppList []AppItem `json:"app_list"`
}

type UserSettings struct {
	Desktop AppList `json:"desktop"`
	Dock    AppList `json:"dock"`
}

type GetSettingsRequest struct {
	Uid int64 `json:"uid" form:"uid"`
}

type GetSettingsResponse struct {
	Uid      int64        `json:"uid"`
	Settings UserSettings `json:"settings"`
}

type UpdateSettingsRequest struct {
	Uid      int64        `json:"uid" form:"uid"`
	Settings UserSettings `json:"settings" form:"settings"`
}

type CommonResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
