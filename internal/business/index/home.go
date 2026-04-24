package index

import (
	"context"

	auth "github.com/armylong/armylong-go/internal/common/auth"
	indexCs "github.com/armylong/armylong-go/internal/cs/index"
	desktopModel "github.com/armylong/armylong-go/internal/model/desktop"
	userModel "github.com/armylong/armylong-go/internal/model/user"
)

type homeBusiness struct{}

var HomeBusiness = &homeBusiness{}

func (h *homeBusiness) DesktopOs(ctx context.Context, req *indexCs.DesktopOsRequest) (res *indexCs.DesktopOsResponse, err error) {
	uid := auth.LoginUid(ctx)
	if uid == 0 {
		return nil, nil
	}

	user, err := userModel.TbUserModel.GetByUid(uid)
	if err != nil || user == nil {
		return nil, nil
	}

	userPermission := userModel.TbAdminUserModel.GetUserPermission(uid)

	apps, err := desktopModel.TbAppModel.ListByPermission(userPermission)
	if err != nil {
		apps = []*desktopModel.TbApp{}
	}

	layout := h.getUserAppLayout(uid, apps)

	return &indexCs.DesktopOsResponse{
		User:           user,
		UserPermission: userPermission,
		Apps:           apps,
		Layout:         layout,
	}, nil
}

// getUserAppLayout 获取用户应用布局
// 逻辑: 先从 tb_user_app 读取已配置的位置, 未配置的默认放桌面
func (h *homeBusiness) getUserAppLayout(uid int64, apps []*desktopModel.TbApp) *indexCs.UserAppLayout {
	if len(apps) == 0 {
		return &indexCs.UserAppLayout{
			DesktopApps: []*indexCs.DesktopAppInfo{},
			DockApps:    []*indexCs.DockAppInfo{},
		}
	}

	userApps, err := desktopModel.TbUserAppModel.ListByUid(uid)
	if err != nil {
		userApps = []*desktopModel.TbUserApp{}
	}

	userAppMap := make(map[int64]*desktopModel.TbUserApp)
	for _, ua := range userApps {
		userAppMap[ua.AppId] = ua
	}

	desktopApps := make([]*indexCs.DesktopAppInfo, 0)
	dockApps := make([]*indexCs.DockAppInfo, 0)

	const (
		cols   = 6
		startX = 2
		startY = 2
		gapX   = 10
		gapY   = 16
	)
	defaultDesktopIndex := 0

	for _, app := range apps {
		ua, hasConfig := userAppMap[app.AppId]

		if hasConfig && ua.Ext != nil {
			if ua.Ext.Position == desktopModel.UserAppPositionDock {
				dockApps = append(dockApps, &indexCs.DockAppInfo{
					AppId:     app.AppId,
					AppName:   app.AppName,
					DockIndex: ua.Ext.DockIndex,
				})
			} else {
				desktopApps = append(desktopApps, &indexCs.DesktopAppInfo{
					AppId:   app.AppId,
					AppName: app.AppName,
					X:       ua.Ext.X,
					Y:       ua.Ext.Y,
				})
			}
		} else {
			col := defaultDesktopIndex % cols
			row := defaultDesktopIndex / cols
			desktopApps = append(desktopApps, &indexCs.DesktopAppInfo{
				AppId:   app.AppId,
				AppName: app.AppName,
				X:       startX + col*gapX,
				Y:       startY + row*gapY,
			})
			defaultDesktopIndex++
		}
	}

	return &indexCs.UserAppLayout{
		DesktopApps: desktopApps,
		DockApps:    dockApps,
	}
}
