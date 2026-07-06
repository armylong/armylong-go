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
func (b *workBusiness) GetWorkList(ctx context.Context, uid int64) (ret *longWorkCs.WorkListResponse, err error) {
	ret = &longWorkCs.WorkListResponse{}
	ret.List = make([]*longWorkCs.TbLongWork, 0)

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

	workList, err := longWorkModel.TbLongWorkModel.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, work := range workList {
		tbLongWork, err := b.BuildTbLongWork(ctx, work, workUser)
		if err != nil {
			return nil, err
		}
		ret.List = append(ret.List, tbLongWork)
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
	tbLongWork, err := b.BuildTbLongWork(ctx, workDetailData.Work, workDetailData.WorkUser)
	if err != nil {
		return nil, err
	}

	return &longWorkCs.WorkDetailResponse{
		Work: tbLongWork,
	}, nil
}

// 组装工作视图
func (b *workBusiness) BuildTbLongWork(ctx context.Context, work *longWorkModel.TbLongWork, workUser *longWorkModel.TbLongWorkUser) (ret *longWorkCs.TbLongWork, err error) {

	if work == nil {
		return nil, fmt.Errorf("工作数据不能为空")
	}
	if work == nil {
		return nil, fmt.Errorf("工作不存在")
	}
	if workUser == nil {
		return nil, fmt.Errorf("用户不存在")
	}

	ret = &longWorkCs.TbLongWork{
		WorkId:          work.WorkId,
		Name:            work.Name,
		IncentivePolicy: work.IncentivePolicy,
		NeedTrial:       work.NeedTrial,
		DailyTotalLimit: work.DailyTotalLimit,
		DailyUidLimit:   work.DailyUidLimit,
		Description:     work.Description,
		// BasePrice:       workDetailData.Work.BasePrice,
	}

	// 定价脱敏
	if workUser.Uid == workUser.TokenUid {
		ret.BasePrice = work.RealPrice
	} else {
		ret.BasePrice = work.BasePrice
	}

	// 只返回生效的奖励政策
	if work.IncentivePolicy != nil {
		filtered := make(longWorkModel.IncentivePolicy, 0, len(*work.IncentivePolicy))
		today := time.Now().Format("2006-01-02")
		for _, item := range *work.IncentivePolicy {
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
