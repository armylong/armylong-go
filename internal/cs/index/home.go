package index

import (
	desktopModel "github.com/armylong/armylong-go/internal/model/desktop"
	userModel "github.com/armylong/armylong-go/internal/model/user"
)

type DesktopOsRequest struct {
}

type DesktopOsResponse struct {
	User    *userModel.TbUser              `json:"user"`
	Setting *userModel.TbUserSetting       `json:"setting"`
	IsAdmin bool                           `json:"is_admin"`
	Apps    []*desktopModel.TbDesktopOsApp `json:"apps"`
}
