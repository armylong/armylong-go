package index

import (
	"context"

	"fmt"

	auth "github.com/armylong/armylong-go/internal/common/auth"
	indexCs "github.com/armylong/armylong-go/internal/cs/index"
	userModel "github.com/armylong/armylong-go/internal/model/user"
	"github.com/gin-gonic/gin"
)

type homeBusiness struct{}

var HomeBusiness = &homeBusiness{}

func (h *homeBusiness) DesktopOs(ctx context.Context, req *indexCs.DesktopOsRequest) (res *indexCs.DesktopOsResponse, err error) {
	uid := auth.LoginUid(ctx.(*gin.Context))
	if uid == 0 {
		return nil, fmt.Errorf("用户未登录")
	}
	user, err := userModel.TbUserModel.GetByUid(uid)
	userSetting, err := userModel.TbUserSettingsModel.GetByUid(uid)
	if err != nil {
		return nil, fmt.Errorf("用户不存在")
	}
	return &indexCs.DesktopOsResponse{
		User:    user,
		Setting: userSetting.Settings,
	}, nil
}
