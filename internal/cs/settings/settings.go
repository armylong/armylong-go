package settings

import (
	userModel "github.com/armylong/armylong-go/internal/model/user"
)

type UpdateSettingsRequest struct {
	Uid      int64                    `json:"uid" form:"uid"`
	Settings *userModel.TbUserSetting `json:"settings" form:"settings"`
}

type SetDesktopAppRequest struct {
	Uid   int64 `json:"uid" form:"uid"`
	AppId int64 `json:"app_id" form:"app_id"`
	X     int   `json:"x" form:"x"`
	Y     int   `json:"y" form:"y"`
}

type SetDockAppRequest struct {
	Uid       int64 `json:"uid" form:"uid"`
	AppId     int64 `json:"app_id" form:"app_id"`
	DockIndex int   `json:"dock_index" form:"dock_index"`
}

type RemoveAppRequest struct {
	Uid   int64 `json:"uid" form:"uid"`
	AppId int64 `json:"app_id" form:"app_id"`
}
