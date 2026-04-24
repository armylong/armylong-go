package settings

import (
	"errors"

	settingsBusiness "github.com/armylong/armylong-go/internal/business/settings"
	"github.com/armylong/armylong-go/internal/cs/settings"
	"github.com/gin-gonic/gin"
)

type SettingsController struct{}

// ActionUpdate 已弃用，返回错误提示使用新接口
func (c *SettingsController) ActionUpdate(ctx *gin.Context, req *settings.UpdateSettingsRequest) (*settings.CommonResponse, error) {
	return nil, errors.New("该接口已弃用，请使用新接口: /settings/set-desktop-app, /settings/set-dock-app")
}

// ActionSetDesktopApp 设置桌面应用位置
func (c *SettingsController) ActionSetDesktopApp(ctx *gin.Context, req *settings.SetDesktopAppRequest) (*settings.CommonResponse, error) {
	if req.Uid <= 0 {
		return nil, errors.New("用户ID不能为空")
	}
	if req.AppId <= 0 {
		return nil, errors.New("应用ID不能为空")
	}
	if req.X < 0 || req.X > 100 || req.Y < 0 || req.Y > 100 {
		return nil, errors.New("坐标必须在0-100之间")
	}
	return settingsBusiness.SettingsBusiness.SetDesktopApp(req)
}

// ActionSetDockApp 设置 Dock 栏应用位置
func (c *SettingsController) ActionSetDockApp(ctx *gin.Context, req *settings.SetDockAppRequest) (*settings.CommonResponse, error) {
	if req.Uid <= 0 {
		return nil, errors.New("用户ID不能为空")
	}
	if req.AppId <= 0 {
		return nil, errors.New("应用ID不能为空")
	}
	if req.DockIndex < 0 {
		return nil, errors.New("Dock位置索引不能为负数")
	}
	return settingsBusiness.SettingsBusiness.SetDockApp(req)
}

// ActionRemoveApp 移除应用（软删除）
func (c *SettingsController) ActionRemoveApp(ctx *gin.Context, req *settings.RemoveAppRequest) (*settings.CommonResponse, error) {
	if req.Uid <= 0 {
		return nil, errors.New("用户ID不能为空")
	}
	if req.AppId <= 0 {
		return nil, errors.New("应用ID不能为空")
	}
	return settingsBusiness.SettingsBusiness.RemoveApp(req)
}
