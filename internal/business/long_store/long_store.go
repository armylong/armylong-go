// Package long_store 提供应用商店相关的业务逻辑
package long_store

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	longStoreCs "github.com/armylong/armylong-go/internal/cs/long_store"
	desktopModel "github.com/armylong/armylong-go/internal/model/desktop"
	userModel "github.com/armylong/armylong-go/internal/model/user"
)

type longStoreBusiness struct{}

var LongStoreBusiness = &longStoreBusiness{}

// hasPermission 检查用户是否有权限访问应用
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

// isSuperAdmin 检查用户是否是超级管理员
func isSuperAdmin(uid int64) bool {
	return userModel.TbAdminUserModel.IsSuperAdmin(uid)
}

// GetAppList 获取应用商店的应用列表
func (b *longStoreBusiness) GetAppList(uid int64) (*longStoreCs.AppListResponse, error) {
	if uid <= 0 {
		return nil, errors.New("用户ID不能为空")
	}

	userPermission := userModel.TbAdminUserModel.GetUserPermission(uid)

	apps, err := desktopModel.TbAppModel.ListForLongStore(userPermission)
	if err != nil {
		return nil, errors.New("获取应用列表失败")
	}

	userApps, err := desktopModel.TbUserAppModel.ListByUid(uid)
	if err != nil {
		userApps = []*desktopModel.TbUserApp{}
	}

	userAppMap := make(map[int64]*desktopModel.TbUserApp)
	for _, ua := range userApps {
		if ua.Status == desktopModel.UserAppStatusInstalled {
			userAppMap[ua.AppId] = ua
		}
	}

	var applications, games []*longStoreCs.AppListItem
	for _, app := range apps {
		_, isInstalled := userAppMap[app.AppId]
		item := &longStoreCs.AppListItem{
			AppId:       app.AppId,
			AppName:     app.AppName,
			Desc:        app.Desc,
			Icon:        app.Icon,
			Url:         app.Url,
			Type:        app.Type,
			Permission:  app.Permission,
			IsInstalled: isInstalled,
		}

		if app.Type == desktopModel.AppTypeApplication {
			applications = append(applications, item)
		} else if app.Type == desktopModel.AppTypeGame {
			games = append(games, item)
		}
	}

	return &longStoreCs.AppListResponse{
		Applications: applications,
		Games:        games,
	}, nil
}

// InstallApp 安装应用到桌面
func (b *longStoreBusiness) InstallApp(req *longStoreCs.InstallAppRequest) (*longStoreCs.CommonResponse, error) {
	if req.Uid <= 0 {
		return nil, errors.New("用户ID不能为空")
	}
	if req.AppId <= 0 {
		return nil, errors.New("应用ID不能为空")
	}

	app, err := desktopModel.TbAppModel.GetByAppId(req.AppId)
	if err != nil || app == nil {
		return nil, errors.New("应用不存在")
	}

	userPermission := userModel.TbAdminUserModel.GetUserPermission(req.Uid)
	if !hasPermission(userPermission, app.Permission) {
		return nil, errors.New("没有权限安装该应用")
	}

	if desktopModel.TbAppModel.IsLongStoreApp(app.AppName) || desktopModel.TbAppModel.IsLongStoreAppByUrl(app.Url) {
		return nil, errors.New("不能安装应用商店本身")
	}

	existing, err := desktopModel.TbUserAppModel.GetByUidAndAppId(req.Uid, req.AppId)
	if err == nil && existing != nil && existing.Status == desktopModel.UserAppStatusInstalled {
		return &longStoreCs.CommonResponse{Success: true, Message: "应用已安装"}, nil
	}

	x, y := desktopModel.TbUserAppModel.FindNextAvailablePosition(req.Uid)

	ext := &desktopModel.UserAppExt{
		Position: desktopModel.UserAppPositionDesktop,
		X:        x,
		Y:        y,
	}

	err = desktopModel.TbUserAppModel.CreateOrUpdate(
		req.Uid,
		req.AppId,
		ext,
		desktopModel.UserAppStatusInstalled,
	)
	if err != nil {
		return nil, errors.New("安装应用失败")
	}

	return &longStoreCs.CommonResponse{Success: true, Message: "安装成功"}, nil
}

// UninstallApp 从桌面卸载应用
func (b *longStoreBusiness) UninstallApp(req *longStoreCs.UninstallAppRequest) (*longStoreCs.CommonResponse, error) {
	if req.Uid <= 0 {
		return nil, errors.New("用户ID不能为空")
	}
	if req.AppId <= 0 {
		return nil, errors.New("应用ID不能为空")
	}

	app, err := desktopModel.TbAppModel.GetByAppId(req.AppId)
	if err != nil || app == nil {
		return nil, errors.New("应用不存在")
	}

	if desktopModel.TbAppModel.IsLongStoreApp(app.AppName) {
		return nil, errors.New("不能卸载应用商店")
	}

	userApp, err := desktopModel.TbUserAppModel.GetByUidAndAppId(req.Uid, req.AppId)
	if err != nil || userApp == nil {
		return &longStoreCs.CommonResponse{Success: true, Message: "应用已卸载"}, nil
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
		return nil, errors.New("卸载应用失败")
	}

	return &longStoreCs.CommonResponse{Success: true, Message: "卸载成功"}, nil
}

// AddApp 超级管理员添加新应用
func (b *longStoreBusiness) AddApp(req *longStoreCs.AddAppRequest) (*longStoreCs.CommonResponse, error) {
	if req.Uid <= 0 {
		return nil, errors.New("用户ID不能为空")
	}
	if req.AppName == "" {
		return nil, errors.New("应用名称不能为空")
	}
	if req.Url == "" {
		return nil, errors.New("应用URL不能为空")
	}

	if !isSuperAdmin(req.Uid) {
		return nil, errors.New("只有超级管理员可以添加应用")
	}

	if desktopModel.TbAppModel.IsLongStoreApp(req.AppName) {
		return nil, errors.New("不能添加应用商店名称")
	}

	existing, _ := desktopModel.TbAppModel.GetByAppName(req.AppName)
	if existing != nil {
		return nil, errors.New("应用名称已存在")
	}

	icon := req.Icon
	if icon == "" {
		icon = "📱"
	}

	app := &desktopModel.TbApp{
		AppName:    req.AppName,
		Desc:       req.Desc,
		Icon:       icon,
		Url:        req.Url,
		Type:       req.Type,
		Permission: req.Permission,
		Status:     1,
	}

	if app.Type == 0 {
		app.Type = desktopModel.AppTypeApplication
	}

	_, err := desktopModel.TbAppModel.Create(app)
	if err != nil {
		return nil, errors.New("添加应用失败")
	}

	return &longStoreCs.CommonResponse{Success: true, Message: "添加成功"}, nil
}

// UpdateApp 超级管理员更新应用
func (b *longStoreBusiness) UpdateApp(req *longStoreCs.UpdateAppRequest) (*longStoreCs.CommonResponse, error) {
	if req.Uid <= 0 {
		return nil, errors.New("用户ID不能为空")
	}
	if req.AppId <= 0 {
		return nil, errors.New("应用ID不能为空")
	}

	if !isSuperAdmin(req.Uid) {
		return nil, errors.New("只有超级管理员可以更新应用")
	}

	existing, err := desktopModel.TbAppModel.GetByAppId(req.AppId)
	if err != nil || existing == nil {
		return nil, errors.New("应用不存在")
	}

	if desktopModel.TbAppModel.IsLongStoreApp(existing.AppName) {
		return nil, errors.New("不能修改应用商店")
	}

	if req.AppName != "" && req.AppName != existing.AppName {
		nameExists, _ := desktopModel.TbAppModel.GetByAppName(req.AppName)
		if nameExists != nil {
			return nil, errors.New("应用名称已存在")
		}
		existing.AppName = req.AppName
	}

	if req.Desc != "" {
		existing.Desc = req.Desc
	}
	if req.Icon != "" {
		existing.Icon = req.Icon
	}
	if req.Url != "" {
		existing.Url = req.Url
	}
	if req.Type != 0 {
		existing.Type = req.Type
	}
	if req.Permission != existing.Permission {
		existing.Permission = req.Permission
	}

	err = desktopModel.TbAppModel.Update(existing)
	if err != nil {
		return nil, errors.New("更新应用失败")
	}

	return &longStoreCs.CommonResponse{Success: true, Message: "更新成功"}, nil
}

// DeleteApp 超级管理员删除应用
func (b *longStoreBusiness) DeleteApp(req *longStoreCs.DeleteAppRequest) (*longStoreCs.CommonResponse, error) {
	if req.Uid <= 0 {
		return nil, errors.New("用户ID不能为空")
	}
	if req.AppId <= 0 {
		return nil, errors.New("应用ID不能为空")
	}

	if !isSuperAdmin(req.Uid) {
		return nil, errors.New("只有超级管理员可以删除应用")
	}

	app, err := desktopModel.TbAppModel.GetByAppId(req.AppId)
	if err != nil || app == nil {
		return nil, errors.New("应用不存在")
	}

	if desktopModel.TbAppModel.IsLongStoreApp(app.AppName) {
		return nil, errors.New("不能删除应用商店")
	}

	err = desktopModel.TbAppModel.Delete(req.AppId)
	if err != nil {
		return nil, errors.New("删除应用失败")
	}

	return &longStoreCs.CommonResponse{Success: true, Message: "删除成功"}, nil
}

// InitUserDesktopApps 初始化用户桌面应用（新用户注册后调用）
// 只安装 long-store 应用
func (b *longStoreBusiness) InitUserDesktopApps(uid int64) error {
	if uid <= 0 {
		return errors.New("用户ID不能为空")
	}

	longStoreApp, err := desktopModel.TbAppModel.GetByAppName(desktopModel.LongStoreAppName)
	if err != nil || longStoreApp == nil {
		return errors.New("应用商店应用不存在")
	}

	ext := &desktopModel.UserAppExt{
		Position: desktopModel.UserAppPositionDesktop,
		X:        2,
		Y:        2,
	}

	err = desktopModel.TbUserAppModel.CreateOrUpdate(
		uid,
		longStoreApp.AppId,
		ext,
		desktopModel.UserAppStatusInstalled,
	)
	if err != nil {
		return errors.New("初始化用户桌面失败")
	}

	return nil
}

// GetUserInstalledApps 获取用户已安装的应用列表
func (b *longStoreBusiness) GetUserInstalledApps(uid int64) (*longStoreCs.DesktopAppsResponse, error) {
	if uid <= 0 {
		return nil, errors.New("用户ID不能为空")
	}

	userApps, err := desktopModel.TbUserAppModel.ListByUid(uid)
	if err != nil {
		userApps = []*desktopModel.TbUserApp{}
	}

	userAppMap := make(map[int64]*desktopModel.TbUserApp)
	for _, ua := range userApps {
		userAppMap[ua.AppId] = ua
	}

	userPermission := userModel.TbAdminUserModel.GetUserPermission(uid)
	allApps, err := desktopModel.TbAppModel.ListByPermission(userPermission)
	if err != nil {
		allApps = []*desktopModel.TbApp{}
	}

	var desktopApps, dockApps []*longStoreCs.DesktopApp
	for _, app := range allApps {
		userApp, exists := userAppMap[app.AppId]
		if !exists || userApp.Status != desktopModel.UserAppStatusInstalled {
			continue
		}

		if userApp.Ext == nil {
			continue
		}

		desktopApp := &longStoreCs.DesktopApp{
			TbApp: app,
			Ext:   userApp.Ext,
		}

		if userApp.Ext.Position == desktopModel.UserAppPositionDesktop {
			desktopApps = append(desktopApps, desktopApp)
		} else if userApp.Ext.Position == desktopModel.UserAppPositionDock {
			dockApps = append(dockApps, desktopApp)
		}
	}

	for i := 0; i < len(dockApps); i++ {
		for j := i + 1; j < len(dockApps); j++ {
			if dockApps[i].Ext.DockIndex > dockApps[j].Ext.DockIndex {
				dockApps[i], dockApps[j] = dockApps[j], dockApps[i]
			}
		}
	}

	return &longStoreCs.DesktopAppsResponse{
		DesktopApps: desktopApps,
		DockApps:    dockApps,
	}, nil
}

func (b *longStoreBusiness) GetStaticPaths() (*longStoreCs.StaticPathsResponse, error) {
	staticDir := "./static"
	entries, err := os.ReadDir(staticDir)
	if err != nil {
		return nil, errors.New("扫描静态目录失败")
	}

	var paths []*longStoreCs.StaticPathItem
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dirName := entry.Name()
		indexFile := filepath.Join(staticDir, dirName, "index.html")
		if _, err := os.Stat(indexFile); err != nil {
			continue
		}

		item := &longStoreCs.StaticPathItem{
			Name: dirName,
			Path: dirName,
		}

		subEntries, _ := os.ReadDir(filepath.Join(staticDir, dirName))
		for _, sub := range subEntries {
			if sub.IsDir() || !strings.HasSuffix(strings.ToLower(sub.Name()), ".md") {
				continue
			}
			name := strings.TrimSuffix(sub.Name(), ".md")
			if name == "" {
				continue
			}
			item.Name = name
			content, err := os.ReadFile(filepath.Join(staticDir, dirName, sub.Name()))
			if err == nil {
				item.Desc = strings.TrimSpace(string(content))
			}
			break
		}

		paths = append(paths, item)
	}

	return &longStoreCs.StaticPathsResponse{Paths: paths}, nil
}
