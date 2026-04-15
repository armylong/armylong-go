package settings

import (
	"errors"

	"github.com/armylong/armylong-go/internal/cs/settings"
	"github.com/armylong/armylong-go/internal/model/user"
	"github.com/gin-gonic/gin"
)

type SettingsController struct {
}

func (c *SettingsController) ActionGet(ctx *gin.Context, req *settings.GetSettingsRequest) (*settings.GetSettingsResponse, error) {
	if req.Uid <= 0 {
		return nil, errors.New("uid不能为空")
	}

	userSettings, err := user.TbUserSettingsModel.GetByUid(req.Uid)
	if err != nil {
		defaultSettings := settings.UserSettings{
			Desktop: settings.AppList{AppList: []settings.AppItem{}},
			Dock:    settings.AppList{AppList: []settings.AppItem{}},
		}
		return &settings.GetSettingsResponse{
			Uid:      req.Uid,
			Settings: defaultSettings,
		}, nil
	}

	resultSettings := convertToResponse(*userSettings.Settings)

	return &settings.GetSettingsResponse{
		Uid:      req.Uid,
		Settings: resultSettings,
	}, nil
}

func convertToResponse(s user.TbUserSetting) settings.UserSettings {
	desktopApps := make([]settings.AppItem, len(s.Desktop.AppList))
	for i, app := range s.Desktop.AppList {
		desktopApps[i] = settings.AppItem{
			Name:  app.AppName,
			About: app.Desc,
			X:     float64(app.X) / 10000,
			Y:     float64(app.Y) / 10000,
		}
	}

	dockApps := make([]settings.AppItem, len(s.Dock.AppList))
	for i, app := range s.Dock.AppList {
		dockApps[i] = settings.AppItem{
			Name:  app.AppName,
			About: app.Desc,
		}
	}

	return settings.UserSettings{
		Desktop: settings.AppList{AppList: desktopApps},
		Dock:    settings.AppList{AppList: dockApps},
	}
}

func convertToModel(s settings.UserSettings) user.TbUserSetting {
	desktopApps := make([]user.TbUserSettingApp, len(s.Desktop.AppList))
	for i, app := range s.Desktop.AppList {
		desktopApps[i] = user.TbUserSettingApp{
			AppName: app.Name,
			Desc:    app.About,
			X:       int(app.X * 10000),
			Y:       int(app.Y * 10000),
		}
	}

	dockApps := make([]user.TbUserSettingApp, len(s.Dock.AppList))
	for i, app := range s.Dock.AppList {
		dockApps[i] = user.TbUserSettingApp{
			AppName: app.Name,
			Desc:    app.About,
		}
	}

	return user.TbUserSetting{
		Desktop: user.TbUserSettingAppList{AppList: desktopApps},
		Dock:    user.TbUserSettingAppList{AppList: dockApps},
	}
}

func (c *SettingsController) ActionUpdate(ctx *gin.Context, req *settings.UpdateSettingsRequest) (*settings.CommonResponse, error) {
	if req.Uid <= 0 {
		return nil, errors.New("uid不能为空")
	}

	modelSettings := convertToModel(req.Settings)

	err := user.TbUserSettingsModel.CreateOrUpdate(req.Uid, modelSettings)
	if err != nil {
		return nil, errors.New("保存设置失败")
	}

	return &settings.CommonResponse{
		Success: true,
		Message: "保存成功",
	}, nil
}
