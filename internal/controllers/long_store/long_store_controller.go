// Package long_store 提供应用商店相关的控制器
// 处理HTTP请求，调用业务层逻辑，返回响应数据
// 路由路径: /long_store/*
// 需要登录认证
package long_store

import (
	"context"

	longStoreBiz "github.com/armylong/armylong-go/internal/business/long_store"
	auth "github.com/armylong/armylong-go/internal/common/auth"
	longStoreCs "github.com/armylong/armylong-go/internal/cs/long_store"
)

// LongStoreController 应用商店控制器
type LongStoreController struct{}

// ActionList 获取应用商店应用列表
// 路由: POST /long_store/list
// 返回应用和游戏两个分类的列表
func (c *LongStoreController) ActionList(ctx context.Context, req *longStoreCs.AppListRequest) (*longStoreCs.AppListResponse, error) {
	uid := auth.LoginUid(ctx)
	if uid == 0 {
		return nil, nil
	}
	return longStoreBiz.LongStoreBusiness.GetAppList(uid)
}

// ActionInstall 安装应用
// 路由: POST /long_store/install
// 参数: app_id-应用ID
func (c *LongStoreController) ActionInstall(ctx context.Context, req *longStoreCs.InstallAppRequest) (*longStoreCs.CommonResponse, error) {
	uid := auth.LoginUid(ctx)
	if uid == 0 {
		return nil, nil
	}
	req.Uid = uid
	return longStoreBiz.LongStoreBusiness.InstallApp(req)
}

// ActionUninstall 卸载应用
// 路由: POST /long_store/uninstall
// 参数: app_id-应用ID
func (c *LongStoreController) ActionUninstall(ctx context.Context, req *longStoreCs.UninstallAppRequest) (*longStoreCs.CommonResponse, error) {
	uid := auth.LoginUid(ctx)
	if uid == 0 {
		return nil, nil
	}
	req.Uid = uid
	return longStoreBiz.LongStoreBusiness.UninstallApp(req)
}

// ActionAdd 添加应用（仅超级管理员）
// 路由: POST /long_store/add
func (c *LongStoreController) ActionAdd(ctx context.Context, req *longStoreCs.AddAppRequest) (*longStoreCs.CommonResponse, error) {
	uid := auth.LoginUid(ctx)
	if uid == 0 {
		return nil, nil
	}
	req.Uid = uid
	return longStoreBiz.LongStoreBusiness.AddApp(req)
}

// ActionUpdate 更新应用（仅超级管理员）
// 路由: POST /long_store/update
func (c *LongStoreController) ActionUpdate(ctx context.Context, req *longStoreCs.UpdateAppRequest) (*longStoreCs.CommonResponse, error) {
	uid := auth.LoginUid(ctx)
	if uid == 0 {
		return nil, nil
	}
	req.Uid = uid
	return longStoreBiz.LongStoreBusiness.UpdateApp(req)
}

// ActionDelete 删除应用（仅超级管理员）
// 路由: POST /long_store/delete
func (c *LongStoreController) ActionDelete(ctx context.Context, req *longStoreCs.DeleteAppRequest) (*longStoreCs.CommonResponse, error) {
	uid := auth.LoginUid(ctx)
	if uid == 0 {
		return nil, nil
	}
	req.Uid = uid
	return longStoreBiz.LongStoreBusiness.DeleteApp(req)
}

// ActionInstalled 获取用户已安装的应用列表
// 路由: POST /long_store/installed
// 返回桌面和Dock栏的已安装应用
func (c *LongStoreController) ActionInstalled(ctx context.Context, req *longStoreCs.AppListRequest) (*longStoreCs.DesktopAppsResponse, error) {
	uid := auth.LoginUid(ctx)
	if uid == 0 {
		return nil, nil
	}
	return longStoreBiz.LongStoreBusiness.GetUserInstalledApps(uid)
}

func (c *LongStoreController) ActionStaticPaths(ctx context.Context, req *longStoreCs.StaticPathsRequest) (*longStoreCs.StaticPathsResponse, error) {
	uid := auth.LoginUid(ctx)
	if uid == 0 {
		return nil, nil
	}
	return longStoreBiz.LongStoreBusiness.GetStaticPaths()
}
