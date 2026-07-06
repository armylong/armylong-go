package long_work

import (
	"context"
	"fmt"
	"sync"
	"time"

	longWorkCs "github.com/armylong/armylong-go/internal/cs/long_work"
	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
)

// 工作管理
type workBusiness struct{}

var WorkBusiness = &workBusiness{}

// 获取工作列表
func (b *workBusiness) GetWorkList(ctx context.Context, uid int64) (ret []*longWorkModel.TbLongWork, err error) {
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

// 获取工作详情 - 工人端
func (b *workBusiness) GetWorkDetail(ctx context.Context, uid int64, workID int64) (*longWorkCs.WorkDetailResponse, error) {

	if uid <= 0 {
		return nil, fmt.Errorf("用户ID不能为空")
	}
	if workID <= 0 {
		return nil, fmt.Errorf("工作ID不能为空")
	}

	workDetailData := &longWorkCs.WorkDetailData{}
	var workErr, workUserErr error

	var waitGroup sync.WaitGroup
	waitGroup.Add(1)
	go func() {
		defer waitGroup.Done()
		workDetailData.WorkUser, workUserErr = UserBusiness.GetWorkUser(ctx, uid)
	}()
	waitGroup.Add(1)
	go func() {
		defer waitGroup.Done()
		workDetailData.Work, workErr = longWorkModel.TbLongWorkModel.GetByWorkId(ctx, workID)
	}()
	waitGroup.Wait()

	if workUserErr != nil {
		return nil, workUserErr
	}
	if workDetailData.WorkUser == nil {
		return nil, fmt.Errorf("用户不存在")
	}
	// 校验用户状态是否正常
	if workDetailData.WorkUser.Status == longWorkModel.UserStatusBanned {
		return nil, fmt.Errorf("用户已被禁用")
	}

	if workErr != nil {
		return nil, workErr
	}
	if workDetailData.Work == nil {
		return nil, fmt.Errorf("工作不存在")
	}

	// 校验工作表格id是否为空
	tbLongWork, err := b.BuildTbLongWork(ctx, workDetailData)
	if err != nil {
		return nil, err
	}

	return &longWorkCs.WorkDetailResponse{
		Work: tbLongWork,
	}, nil
}

// 组装工作视图
func (b *workBusiness) BuildTbLongWork(ctx context.Context, workDetailData *longWorkCs.WorkDetailData) (ret *longWorkCs.TbLongWork, err error) {

	if workDetailData == nil {
		return nil, fmt.Errorf("工作数据不能为空")
	}
	if workDetailData.Work == nil {
		return nil, fmt.Errorf("工作不存在")
	}
	if workDetailData.WorkUser == nil {
		return nil, fmt.Errorf("用户不存在")
	}

	ret = &longWorkCs.TbLongWork{
		WorkId:          workDetailData.Work.WorkId,
		Name:            workDetailData.Work.Name,
		IncentivePolicy: workDetailData.Work.IncentivePolicy,
		NeedTrial:       workDetailData.Work.NeedTrial,
		DailyTotalLimit: workDetailData.Work.DailyTotalLimit,
		DailyUidLimit:   workDetailData.Work.DailyUidLimit,
		Description:     workDetailData.Work.Description,
		// BasePrice:       workDetailData.Work.BasePrice,
	}

	// 定价脱敏
	if workDetailData.WorkUser.Uid == workDetailData.WorkUser.TokenUid {
		ret.BasePrice = workDetailData.Work.RealPrice
	} else {
		ret.BasePrice = workDetailData.Work.BasePrice
	}

	// 只返回生效的奖励政策
	if workDetailData.Work.IncentivePolicy != nil {
		filtered := make(longWorkModel.IncentivePolicy, 0, len(*workDetailData.Work.IncentivePolicy))
		today := time.Now().Format("2006-01-02")
		for _, item := range *workDetailData.Work.IncentivePolicy {
			if item.StartDate != "" && item.StartDate > today {
				continue // 未生效
			}
			if item.EndDate != "" && item.EndDate < today {
				continue // 已过期
			}
			filtered = append(filtered, item)
		}
		ret.IncentivePolicy = &filtered
	}

	return ret, nil
}
