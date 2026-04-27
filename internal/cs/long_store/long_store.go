// Package long_store 提供应用商店相关的请求/响应结构定义
package long_store

import (
	desktopModel "github.com/armylong/armylong-go/internal/model/desktop"
)

// ==================== 通用响应结构 ====================

type CommonResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// ==================== 应用列表相关结构 ====================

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

// ==================== 安装/卸载相关结构 ====================

type InstallAppRequest struct {
	Uid   int64 `json:"uid" form:"uid"`
	AppId int64 `json:"app_id" form:"app_id"`
}

type UninstallAppRequest struct {
	Uid   int64 `json:"uid" form:"uid"`
	AppId int64 `json:"app_id" form:"app_id"`
}

// ==================== 超管添加应用相关结构 ====================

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

// ==================== 桌面应用相关结构（用于获取已安装应用）====================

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
	Name string `json:"name"`
	Path string `json:"path"`
	Desc string `json:"desc"`
}

type StaticPathsResponse struct {
	Paths []*StaticPathItem `json:"paths"`
}
