package long_work

import (
	"context"
	"fmt"

	longWorkCs "github.com/armylong/armylong-go/internal/cs/long_work"
	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
)

// 工作管理
type workBusiness struct{}

var WorkBusiness = &workBusiness{}

// 获取工作列表
func (w *workBusiness) GetWorkList(ctx context.Context, uid int64) (ret []*longWorkModel.TbLongWork, err error) {
	workUser, err := UserBusiness.GetWorkUser(ctx, uid)
	if err != nil {
		return nil, err
	}
	if workUser == nil {
		return nil, fmt.Errorf("用户不存在")
	}
	// 校验用户状态是否正常
	if workUser.Status == longWorkModel.UserStatusBanned {
		return nil, fmt.Errorf("用户已被禁用")
	}

	// 如果用户前置配置未完成, 则不返回工作列表
	config, err := BaseBusiness.GetUserAccess(ctx, uid, 0)
	if err != nil {
		return nil, err
	}

	if config.Configured == ConfiguredNo {
		return nil, nil
	}

	ret, err = longWorkModel.TbLongWorkModel.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, work := range ret {
		if workUser.Uid == workUser.TokenUid {
			work.BasePrice = work.RealPrice
		} else {
			work.RealPrice = work.BasePrice
		}
	}

	return ret, nil
}

// 新建/更新工作
func (w *workBusiness) SaveWork(ctx context.Context, work *longWorkModel.TbLongWork) (err error) {
	if work == nil {
		return fmt.Errorf("工作不能为空")
	}
	// 校验工作名称是否为空
	if work.Name == "" {
		return fmt.Errorf("工作名称不能为空")
	}

	if work.FeishuBaseToken == "" {
		return fmt.Errorf("飞书基础token不能为空")
	}

	if work.FeishuTableId == "" {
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
func (w *workBusiness) GetWorkListByPage(ctx context.Context, page, limit int) ([]*longWorkModel.TbLongWork, int64, error) {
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

// 获取工作详情
func (w *workBusiness) GetWorkDetail(ctx context.Context, uid int64, workID int64) (*longWorkCs.WorkDetailResponse, error) {
	workUser, err := UserBusiness.GetWorkUser(ctx, uid)
	if err != nil {
		return nil, err
	}
	if workUser == nil {
		return nil, fmt.Errorf("用户不存在")
	}
	// 校验用户状态是否正常
	if workUser.Status == longWorkModel.UserStatusBanned {
		return nil, fmt.Errorf("用户已被禁用")
	}

	if workID <= 0 {
		return nil, fmt.Errorf("工作ID不能为空")
	}
	work, err := longWorkModel.TbLongWorkModel.GetByWorkId(ctx, workID)
	if err != nil {
		return nil, err
	}
	if work != nil {
		if workUser.Uid == workUser.TokenUid {
			work.BasePrice = work.RealPrice
		} else {
			work.RealPrice = work.BasePrice
		}
	}

	return &longWorkCs.WorkDetailResponse{
		Work: work,
	}, nil
}
