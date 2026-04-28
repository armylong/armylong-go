package long_store

import (
	"context"

	longStoreBiz "github.com/armylong/armylong-go/internal/business/long_store"
	"github.com/armylong/armylong-go/internal/middlewares"
	longStoreCs "github.com/armylong/armylong-go/internal/cs/long_store"
)

type LongStoreController struct{}

func (c *LongStoreController) ActionList(ctx context.Context, req *longStoreCs.AppListRequest) (*longStoreCs.AppListResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	if uid == 0 {
		return nil, nil
	}
	return longStoreBiz.LongStoreBusiness.GetAppList(uid)
}

func (c *LongStoreController) ActionInstall(ctx context.Context, req *longStoreCs.InstallAppRequest) error {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	if uid == 0 {
		return nil
	}
	req.Uid = uid
	return longStoreBiz.LongStoreBusiness.InstallApp(req)
}

func (c *LongStoreController) ActionUninstall(ctx context.Context, req *longStoreCs.UninstallAppRequest) error {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	if uid == 0 {
		return nil
	}
	req.Uid = uid
	return longStoreBiz.LongStoreBusiness.UninstallApp(req)
}

func (c *LongStoreController) ActionAdd(ctx context.Context, req *longStoreCs.AddAppRequest) error {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	if uid == 0 {
		return nil
	}
	req.Uid = uid
	return longStoreBiz.LongStoreBusiness.AddApp(req)
}

func (c *LongStoreController) ActionUpdate(ctx context.Context, req *longStoreCs.UpdateAppRequest) error {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	if uid == 0 {
		return nil
	}
	req.Uid = uid
	return longStoreBiz.LongStoreBusiness.UpdateApp(req)
}

func (c *LongStoreController) ActionDelete(ctx context.Context, req *longStoreCs.DeleteAppRequest) error {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	if uid == 0 {
		return nil
	}
	req.Uid = uid
	return longStoreBiz.LongStoreBusiness.DeleteApp(req)
}

func (c *LongStoreController) ActionInstalled(ctx context.Context, req *longStoreCs.AppListRequest) (*longStoreCs.DesktopAppsResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	if uid == 0 {
		return nil, nil
	}
	return longStoreBiz.LongStoreBusiness.GetUserInstalledApps(uid)
}

func (c *LongStoreController) ActionStaticPaths(ctx context.Context, req *longStoreCs.StaticPathsRequest) (*longStoreCs.StaticPathsResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	if uid == 0 {
		return nil, nil
	}
	return longStoreBiz.LongStoreBusiness.GetStaticPaths()
}
