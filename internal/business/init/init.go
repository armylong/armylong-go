package init

import (
	"context"
	"fmt"

	ppzModel "github.com/armylong/armylong-go/internal/model/ppz"
	userModel "github.com/armylong/armylong-go/internal/model/user"
	initCs "github.com/armylong/armylong-go/internal/cs/init"
)

type initBusiness struct{}

var InitBusiness = &initBusiness{}

func (b *initBusiness) Init(ctx context.Context, uid int64) (*initCs.InitResponse, error) {
	if uid == 0 {
		return nil, fmt.Errorf("请先登录")
	}

	u, err := userModel.TbUserModel.GetByUid(uid)
	if err != nil || u == nil {
		return nil, fmt.Errorf("用户不存在")
	}

	ppzUser, err := ppzModel.TbPpzUserModel.GetOrCreateByUid(uid)
	if err != nil {
		return nil, fmt.Errorf("获取拼拼坐用户信息失败: %w", err)
	}

	return &initCs.InitResponse{
		User: &initCs.UserInfo{
			Uid:     u.Uid,
			Account: u.Account,
			Name:    u.Name,
			Email:   u.Email,
			Phone:   u.Phone,
			Status:  u.Status,
		},
		PpzUser: &initCs.PpzUserInfo{
			CarCount:     ppzUser.CarCount,
			Status:       ppzUser.Status,
			DriverStatus: ppzUser.DriverStatus,
		},
	}, nil
}
