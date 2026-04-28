package long_store

import (
	desktopModel "github.com/armylong/armylong-go/internal/model/desktop"
)

type AppListRequest struct{}

type AppListItem struct {
	AppId       int64  `json:"app_id"`
	AppName     string `json:"app_name"`
	Desc        string `json:"desc"`
	Icon        string `json:"icon"`
	Url         string `json:"url"`
	Type        int    `json:"type"`
	Permission  int    `json:"permission"`
	IsInstalled bool   `json:"is_installed"`
}

type AppListResponse struct {
	Applications []*AppListItem `json:"applications"`
	Games        []*AppListItem `json:"games"`
}

type InstallAppRequest struct {
	Uid   int64 `json:"uid" form:"uid"`
	AppId int64 `json:"app_id" form:"app_id"`
}

type UninstallAppRequest struct {
	Uid   int64 `json:"uid" form:"uid"`
	AppId int64 `json:"app_id" form:"app_id"`
}

type AddAppRequest struct {
	Uid        int64  `json:"uid" form:"uid"`
	AppName    string `json:"app_name" form:"app_name"`
	Desc       string `json:"desc" form:"desc"`
	Icon       string `json:"icon" form:"icon"`
	Url        string `json:"url" form:"url"`
	Type       int    `json:"type" form:"type"`
	Permission int    `json:"permission" form:"permission"`
}

type UpdateAppRequest struct {
	Uid        int64  `json:"uid" form:"uid"`
	AppId      int64  `json:"app_id" form:"app_id"`
	AppName    string `json:"app_name" form:"app_name"`
	Desc       string `json:"desc" form:"desc"`
	Icon       string `json:"icon" form:"icon"`
	Url        string `json:"url" form:"url"`
	Type       int    `json:"type" form:"type"`
	Permission int    `json:"permission" form:"permission"`
}

type DeleteAppRequest struct {
	Uid   int64 `json:"uid" form:"uid"`
	AppId int64 `json:"app_id" form:"app_id"`
}

type DesktopApp struct {
	*desktopModel.TbApp
	Ext *desktopModel.UserAppExt `json:"ext"`
}

type DesktopAppsResponse struct {
	DesktopApps []*DesktopApp `json:"desktop_apps"`
	DockApps    []*DesktopApp `json:"dock_apps"`
}

type StaticPathsRequest struct{}

type StaticPathItem struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	Desc       string `json:"desc"`
	Type       int    `json:"type"`
	Permission int    `json:"permission"`
}

type StaticPathsResponse struct {
	Paths []*StaticPathItem `json:"paths"`
}
