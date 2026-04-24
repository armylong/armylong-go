package settings

import (
	"errors"

	settingsCs "github.com/armylong/armylong-go/internal/cs/settings"
	desktopModel "github.com/armylong/armylong-go/internal/model/desktop"
	userModel "github.com/armylong/armylong-go/internal/model/user"
)

type settingsBusiness struct{}

var SettingsBusiness = &settingsBusiness{}

// hasPermission 检查用户是否有权限访问应用
// 用户权限: 0=普通用户, 1=超管, 2=管理员
// 应用权限: 0=所有人可见, 1=仅超管可见, 2=管理员和超管可见
func hasPermission(userPermission, appPermission int) bool {
	switch userPermission {
	case userModel.UserPermissionSuperAdmin:
		return true
	case userModel.UserPermissionAdmin:
		return appPermission == userModel.UserPermissionNormal || appPermission == userModel.UserPermissionAdmin
	default:
		return appPermission == userModel.UserPermissionNormal
	}
}

func (b *settingsBusiness) SetDesktopApp(req *settingsCs.SetDesktopAppRequest) (*settingsCs.CommonResponse, error) {
	if req.Uid <= 0 {
		return nil, errors.New("用户ID不能为空")
	}
	if req.AppId <= 0 {
		return nil, errors.New("应用ID不能为空")
	}
	if req.X < 0 || req.X > 100 || req.Y < 0 || req.Y > 100 {
		return nil, errors.New("坐标必须在0-100之间")
	}

	app, err := desktopModel.TbAppModel.GetByAppId(req.AppId)
	if err != nil || app == nil {
		return nil, errors.New("应用不存在")
	}

	userPermission := userModel.TbAdminUserModel.GetUserPermission(req.Uid)
	if !hasPermission(userPermission, app.Permission) {
		return nil, errors.New("没有权限访问该应用")
	}

	ext := &desktopModel.UserAppExt{
		Position: desktopModel.UserAppPositionDesktop,
		X:        req.X,
		Y:        req.Y,
	}

	err = desktopModel.TbUserAppModel.CreateOrUpdate(
		req.Uid,
		req.AppId,
		ext,
		desktopModel.UserAppStatusInstalled,
	)
	if err != nil {
		return nil, errors.New("保存应用位置失败")
	}

	return &settingsCs.CommonResponse{Success: true, Message: "保存成功"}, nil
}

func (b *settingsBusiness) SetDockApp(req *settingsCs.SetDockAppRequest) (*settingsCs.CommonResponse, error) {
	if req.Uid <= 0 {
		return nil, errors.New("用户ID不能为空")
	}
	if req.AppId <= 0 {
		return nil, errors.New("应用ID不能为空")
	}
	if req.DockIndex < 0 {
		return nil, errors.New("Dock位置索引不能为负数")
	}

	app, err := desktopModel.TbAppModel.GetByAppId(req.AppId)
	if err != nil || app == nil {
		return nil, errors.New("应用不存在")
	}

	userPermission := userModel.TbAdminUserModel.GetUserPermission(req.Uid)
	if !hasPermission(userPermission, app.Permission) {
		return nil, errors.New("没有权限访问该应用")
	}

	currentDockApps, err := desktopModel.TbUserAppModel.ListDockAppsByUid(req.Uid)
	if err != nil {
		return nil, errors.New("获取当前Dock栏应用失败")
	}

	var existingApp *desktopModel.TbUserApp
	for _, ua := range currentDockApps {
		if ua.AppId == req.AppId {
			existingApp = ua
			break
		}
	}

	if existingApp != nil {
		oldIndex := existingApp.Ext.DockIndex
		newIndex := req.DockIndex

		if oldIndex != newIndex {
			for _, ua := range currentDockApps {
				if ua.AppId == req.AppId {
					continue
				}

				if oldIndex < newIndex {
					if ua.Ext.DockIndex > oldIndex && ua.Ext.DockIndex <= newIndex {
						ua.Ext.DockIndex--
						_ = desktopModel.TbUserAppModel.Update(ua)
					}
				} else {
					if ua.Ext.DockIndex >= newIndex && ua.Ext.DockIndex < oldIndex {
						ua.Ext.DockIndex++
						_ = desktopModel.TbUserAppModel.Update(ua)
					}
				}
			}
		}
	} else {
		for _, ua := range currentDockApps {
			if ua.Ext.DockIndex >= req.DockIndex {
				ua.Ext.DockIndex++
				_ = desktopModel.TbUserAppModel.Update(ua)
			}
		}
	}

	ext := &desktopModel.UserAppExt{
		Position:  desktopModel.UserAppPositionDock,
		DockIndex: req.DockIndex,
	}

	err = desktopModel.TbUserAppModel.CreateOrUpdate(
		req.Uid,
		req.AppId,
		ext,
		desktopModel.UserAppStatusInstalled,
	)
	if err != nil {
		return nil, errors.New("保存应用位置失败")
	}

	return &settingsCs.CommonResponse{Success: true, Message: "保存成功"}, nil
}

func (b *settingsBusiness) RemoveApp(req *settingsCs.RemoveAppRequest) (*settingsCs.CommonResponse, error) {
	if req.Uid <= 0 {
		return nil, errors.New("用户ID不能为空")
	}
	if req.AppId <= 0 {
		return nil, errors.New("应用ID不能为空")
	}

	userApp, err := desktopModel.TbUserAppModel.GetByUidAndAppId(req.Uid, req.AppId)
	if err != nil || userApp == nil {
		return &settingsCs.CommonResponse{Success: true, Message: "应用已移除"}, nil
	}

	if userApp.Ext != nil && userApp.Ext.Position == desktopModel.UserAppPositionDock {
		removedIndex := userApp.Ext.DockIndex
		dockApps, _ := desktopModel.TbUserAppModel.ListDockAppsByUid(req.Uid)
		for _, ua := range dockApps {
			if ua.AppId == req.AppId {
				continue
			}
			if ua.Ext.DockIndex > removedIndex {
				ua.Ext.DockIndex--
				_ = desktopModel.TbUserAppModel.Update(ua)
			}
		}
	}

	err = desktopModel.TbUserAppModel.Delete(req.Uid, req.AppId)
	if err != nil {
		return nil, errors.New("移除应用失败")
	}

	return &settingsCs.CommonResponse{Success: true, Message: "移除成功"}, nil
}
