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
	if err != nil {
		return nil, nil
	}

	apps, err := desktopModel.TbDesktopOsAppModel.ListActive()
	if err != nil {
		apps = []*desktopModel.TbDesktopOsApp{}
	}

	userSetting, err := userModel.TbUserSettingsModel.GetByUid(uid)
	isAdmin := userModel.TbAdminUserModel.IsAdmin(uid)
	if err != nil {
		return &indexCs.DesktopOsResponse{
			User:    user,
			Setting: &userModel.TbUserSetting{},
			IsAdmin: isAdmin,
			Apps:    apps,
		}, nil
	}
	return &indexCs.DesktopOsResponse{
		User:    user,
		Setting: userSetting.Settings,
		IsAdmin: isAdmin,
		Apps:    apps,
	}, nil
}
