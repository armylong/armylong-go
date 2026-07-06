package long_work

import (
	"context"
	"fmt"

	longWorkCs "github.com/armylong/armylong-go/internal/cs/long_work"
	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
	userModel "github.com/armylong/armylong-go/internal/model/user"
	websocketregistry "github.com/armylong/armylong-go/internal/websocket_registry"
)

// 后台管理
type adminBusiness struct{}

var AdminBusiness = &adminBusiness{}

// -------------------------------------------------------------------- 工作管理

// 新建/更新工作 - admin
func (b *adminBusiness) SaveWork(ctx context.Context, work *longWorkModel.TbLongWork) (err error) {
	if work == nil {
		return fmt.Errorf("工作不能为空")
	}
	// 校验工作名称是否为空
	if work.Name == "" {
		return fmt.Errorf("工作名称不能为空")
	}
	if work.RemoteTable == nil {
		return fmt.Errorf("飞书表格配置不能为空")
	}

	if work.RemoteTable.Token == "" {
		return fmt.Errorf("飞书表格token不能为空")
	}
	if work.RemoteTable.TableId == "" {
		return fmt.Errorf("飞书表格id不能为空")
	}

	if work.RealPrice <= 0 {
		return fmt.Errorf("真实定价不能为空")
	}

	if work.BasePrice <= 0 {
		return fmt.Errorf("基础价格不能为空")
	}

	if work.BasePrice > work.RealPrice {
		return fmt.Errorf("基础价格不能大于真实定价")
	}

	if work.IncentivePolicy != nil {
		for _, policy := range *work.IncentivePolicy {
			if policy.Count <= 0 {
				return fmt.Errorf("请指定所需完成条数")
			}
			if policy.Bonus <= 0 {
				return fmt.Errorf("请指定奖励金额")
			}
		}
	}

	if work.WorkId <= 0 {
		_, err = longWorkModel.TbLongWorkModel.Create(ctx, work)
	} else {
		err = longWorkModel.TbLongWorkModel.Update(ctx, work)
	}

	return err
}

// 分页获取工作列表 - admin
func (b *adminBusiness) GetWorkListByPage(ctx context.Context, page, limit int) ([]*longWorkModel.TbLongWork, int64, error) {
	offset := (page - 1) * limit
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 {
		limit = 10
	}
	limit = min(limit, 100)
	return longWorkModel.TbLongWorkModel.FindPage(ctx, offset, limit, "", nil, "")
}

// -------------------------------------------------------------------- 用户管理
// 分页查询用户列表 - admin
func (b *adminBusiness) GetWorkUserDetailList(ctx context.Context, page, limit int) (ret []*longWorkCs.WorkUserDetail, total int64, err error) {
	offset := (page - 1) * limit
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 {
		limit = 10
	}
	limit = min(limit, 100)
	workUsers, total, err := longWorkModel.TbLongWorkUserModel.FindPage(ctx, offset, limit, "", nil, "")
	if err != nil {
		return nil, 0, err
	}
	uids := make([]int64, 0, len(workUsers))
	for _, user := range workUsers {
		uids = append(uids, user.Uid)
	}
	users, err := userModel.TbUserModel.GetByUids(ctx, uids)
	if err != nil {
		return nil, 0, err
	}
	ret = []*longWorkCs.WorkUserDetail{}
	for _, workUser := range workUsers {
		workUserDetial := longWorkCs.WorkUserDetail{
			WorkUser: workUser,
		}
		for _, user := range users {
			if user.Uid == workUser.Uid {
				workUserDetial.User = user
			}
		}
		workUserDetial.Agent = websocketregistry.GetAgent(workUser.Uid)
		ret = append(ret, &workUserDetial)
	}

	return ret, total, nil
}

// 封禁用户
func (b *adminBusiness) Ban(ctx context.Context, uid int64) error {
	return longWorkModel.TbLongWorkUserModel.Ban(ctx, uid)
}

// 解封用户
func (b *adminBusiness) Unban(ctx context.Context, uid int64) error {
	return longWorkModel.TbLongWorkUserModel.Unban(ctx, uid)
}
