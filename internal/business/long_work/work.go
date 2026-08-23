package long_work

import (
	"context"
	"fmt"
	"sync"
	"time"

	longWorkCs "github.com/armylong/armylong-go/internal/cs/long_work"
	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
	"github.com/spf13/cast"
)

// 工作管理
type workBusiness struct{}

var WorkBusiness = &workBusiness{}

// 获取工作列表
func (b *workBusiness) GetWorkList(ctx context.Context, uid int64) (ret *longWorkCs.WorkListResponse, err error) {
	ret = &longWorkCs.WorkListResponse{}
	ret.List = make([]*longWorkCs.WorkDetail, 0)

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
		workDetailData := &longWorkCs.WorkDetailModelData{
			Work:     work,
			WorkUser: workUser,
		}
		tbLongWork, err := b.BuildTbLongWork(ctx, workDetailData)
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

	workDetailData, err := b.GetWorkDetailModelData(ctx, uid, workID)
	if err != nil {
		return nil, err
	}

	hitPolicies := IncentiveBusiness.GetHitPolicies(ctx, uid, workID, workDetailData.Work.IncentivePolicy, time.Now(), []int{longWorkModel.TaskStatusUserSubmit, longWorkModel.TaskStatusSystemSubmit, longWorkModel.TaskStatusPassed, longWorkModel.TaskStatusRejected})

	// 组装工作视图
	workDetail, err := b.BuildTbLongWork(ctx, workDetailData)
	if err != nil {
		return nil, err
	}

	// 组装进度视图
	progressData, err := b.BuildProgressData(ctx, workDetailData, hitPolicies)
	if err != nil {
		return nil, err
	}

	// 组装数据视图
	statsData, err := b.BuildStatsData(ctx, workDetailData)
	if err != nil {
		return nil, err
	}

	go func() {
		// 从远程同步工作资源目录
		CommandBusiness.pullWorkResource(ctx, uid, workID)
	}()

	return &longWorkCs.WorkDetailResponse{
		Work:      workDetail,
		Progress:  progressData,
		TaskStats: statsData,
	}, nil
}

// 获取工作数据
func (b *workBusiness) GetWorkDetailModelData(ctx context.Context, uid, workID int64) (*longWorkCs.WorkDetailModelData, error) {
	workDetailData := &longWorkCs.WorkDetailModelData{
		TaskStats: &longWorkCs.TaskStatsData{},
	}
	var workErr, workUserErr, taskTotalErr, taskTodayTotalErr, taskTotalPassedErr, taskTotalRejectedErr, taskTotalPendingErr, taskTotalDiscardedErr error

	var waitGroup sync.WaitGroup

	// 查询用户数据
	waitGroup.Add(1)
	go func() {
		defer waitGroup.Done()
		workDetailData.WorkUser, workUserErr = UserBusiness.GetWorkUser(ctx, uid)
	}()

	// 查询工作数据
	waitGroup.Add(1)
	go func() {
		defer waitGroup.Done()
		workDetailData.Work, workErr = longWorkModel.TbLongWorkModel.GetByWorkId(ctx, workID)
	}()

	// 查询今日所有用户提交数
	waitGroup.Add(1)
	go func() {
		defer waitGroup.Done()
		workDetailData.TaskStats.TodayAllUserTotal, taskTotalErr = longWorkModel.TbLongWorkTaskModel.CountTodayByUid(ctx, workID, 0, nil)
	}()

	// 查询今日提交数
	waitGroup.Add(1)
	go func() {
		defer waitGroup.Done()
		workDetailData.TaskStats.TodayTotal, taskTodayTotalErr = longWorkModel.TbLongWorkTaskModel.CountTodayByUid(ctx, workID, uid, nil)
	}()

	// 查询总提交数
	waitGroup.Add(1)
	go func() {
		defer waitGroup.Done()
		workDetailData.TaskStats.Total, taskTotalErr = longWorkModel.TbLongWorkTaskModel.CountByWhere(ctx, "status > ? AND uid = ? AND work_id = ?", longWorkModel.TaskStatusNew, uid, workID)
	}()

	// 查询总审核通过数
	waitGroup.Add(1)
	go func() {
		defer waitGroup.Done()
		workDetailData.TaskStats.Passed, taskTotalPassedErr = longWorkModel.TbLongWorkTaskModel.CountByWhere(ctx, "status = ? AND uid = ? AND work_id = ?", longWorkModel.TaskStatusPassed, uid, workID)
	}()

	// 查询总审核驳回数
	waitGroup.Add(1)
	go func() {
		defer waitGroup.Done()
		workDetailData.TaskStats.Rejected, taskTotalRejectedErr = longWorkModel.TbLongWorkTaskModel.CountByWhere(ctx, "status = ? AND uid = ? AND work_id = ?", longWorkModel.TaskStatusRejected, uid, workID)
	}()

	// 查询总审核中数
	waitGroup.Add(1)
	go func() {
		defer waitGroup.Done()
		workDetailData.TaskStats.Pending, taskTotalPendingErr = longWorkModel.TbLongWorkTaskModel.CountByWhere(ctx, "status in (?, ?) AND uid = ? AND work_id = ?", longWorkModel.TaskStatusUserSubmit, longWorkModel.TaskStatusSystemSubmit, uid, workID)
	}()

	// 查询总废弃数
	waitGroup.Add(1)
	go func() {
		defer waitGroup.Done()
		workDetailData.TaskStats.Discarded, taskTotalDiscardedErr = longWorkModel.TbLongWorkTaskModel.CountByWhere(ctx, "status = ? AND uid = ? AND work_id = ?", longWorkModel.TaskStatusDiscarded, uid, workID)
	}()
	waitGroup.Wait()

	if workUserErr != nil {
		return nil, workUserErr
	}
	if workDetailData.WorkUser == nil {
		return nil, fmt.Errorf("用户不存在")
	}
	// 校验用户状态是否正常
	if workDetailData.WorkUser.Status != longWorkModel.UserStatusNormal {
		return nil, fmt.Errorf("用户状态异常")
	}

	if workErr != nil {
		return nil, workErr
	}
	if workDetailData.Work == nil {
		return nil, fmt.Errorf("工作不存在")
	}

	if taskTotalErr != nil {
		return nil, taskTotalErr
	}
	if taskTodayTotalErr != nil {
		return nil, taskTodayTotalErr
	}
	if taskTotalPassedErr != nil {
		return nil, taskTotalPassedErr
	}
	if taskTotalRejectedErr != nil {
		return nil, taskTotalRejectedErr
	}
	if taskTotalPendingErr != nil {
		return nil, taskTotalPendingErr
	}
	if taskTotalDiscardedErr != nil {
		return nil, taskTotalDiscardedErr
	}

	return workDetailData, nil
}

// 组装工作视图
func (b *workBusiness) BuildTbLongWork(ctx context.Context, workDetailData *longWorkCs.WorkDetailModelData) (ret *longWorkCs.WorkDetail, err error) {

	if workDetailData == nil {
		return nil, fmt.Errorf("工作数据不能为空")
	}

	if workDetailData.Work == nil {
		return nil, fmt.Errorf("工作数据不能为空")
	}
	if workDetailData.WorkUser == nil {
		return nil, fmt.Errorf("用户不存在")
	}

	work := workDetailData.Work
	workUser := workDetailData.WorkUser

	ret = &longWorkCs.WorkDetail{
		WorkId:          work.WorkId,
		Name:            work.Name,
		IncentivePolicy: work.IncentivePolicy,
		NeedTrial:       work.NeedTrial,
		DailyTotalLimit: work.DailyTotalLimit,
		DailyUidLimit:   work.DailyUidLimit,
		Description:     work.Description,
		Status:          work.Status,
		BasePrice:       work.BasePrice,
	}

	// 定价脱敏
	if workUser.Uid == workUser.TokenUid {
		ret.BasePrice = work.RealPrice
	}

	// 只返回生效的奖励政策
	ret.IncentivePolicy = IncentiveBusiness.FormatIncentiveResult(ctx, work.IncentivePolicy)

	return ret, nil
}

// 组装进度视图
func (b *workBusiness) BuildProgressData(ctx context.Context, workDetailData *longWorkCs.WorkDetailModelData, hitPolicies []longWorkModel.IncentiveItem) (ret *longWorkCs.ProgressData, err error) {
	if workDetailData == nil {
		return nil, fmt.Errorf("工作数据不能为空")
	}

	if workDetailData.Work == nil {
		return nil, fmt.Errorf("工作数据不能为空")
	}
	if workDetailData.WorkUser == nil {
		return nil, fmt.Errorf("用户不存在")
	}
	if workDetailData.TaskStats == nil {
		return nil, nil
	}

	work := workDetailData.Work
	// workUser := workDetailData.WorkUser
	taskStats := workDetailData.TaskStats

	ret = &longWorkCs.ProgressData{}

	// 命中的奖励政策金额
	var todayEarnings, totalEarnings int64
	if len(hitPolicies) > 0 {
		for _, item := range hitPolicies {
			switch item.BonusType {
			case longWorkModel.BonusTypePerItem:
				// 每条加成
				todayEarnings += item.Bonus
			case longWorkModel.BonusTypeLumpSum:
				// 一次性奖励
				totalEarnings += item.Bonus
			}
		}
	}

	// 累计收益
	if taskStats.Total > 0 {
		ret.TotalEstimate = taskStats.Total * work.BasePrice
		ret.TotalEstimateFormula = fmt.Sprintf("累计: 提交%d条 * 基础定价¥%.2f", taskStats.Total, cast.ToFloat64(work.BasePrice/100))
		if totalEarnings > 0 {
			ret.TotalEstimate = taskStats.Total*work.BasePrice + totalEarnings
			ret.TotalEstimateFormula = fmt.Sprintf("累计: 提交%d条 * 基础定价¥%.2f + 一次性奖励¥%.2f", taskStats.Total, cast.ToFloat64(work.BasePrice/100), cast.ToFloat64(totalEarnings/100))
		}
		if todayEarnings > 0 {
			ret.TotalEstimate = taskStats.Total*(work.BasePrice+todayEarnings) + totalEarnings
			ret.TotalEstimateFormula = fmt.Sprintf("累计: 提交%d条 * (基础定价¥%.2f + 每条奖励¥%.2f) + 一次性奖励¥%.2f", taskStats.Total, cast.ToFloat64(work.BasePrice/100), cast.ToFloat64(todayEarnings/100), cast.ToFloat64(totalEarnings/100))
		}
	}

	// 今日收益
	ret.TodayEstimate = todayEarnings * work.BasePrice
	ret.TodayEstimateFormula = fmt.Sprintf("今日: 提交%d条 * 基础定价¥%.2f", taskStats.TodayTotal, cast.ToFloat64(work.BasePrice/100))
	if taskStats.TodayTotal > 0 {
		if todayEarnings > 0 {
			ret.TodayEstimate = todayEarnings * (work.BasePrice + todayEarnings)
			ret.TodayEstimateFormula = fmt.Sprintf("今日: 提交%d条 * (基础定价¥%.2f + 每条奖励¥%.2f)", taskStats.TodayTotal, cast.ToFloat64(work.BasePrice/100), cast.ToFloat64(todayEarnings/100))
		}
	}

	// 我的配额
	if work.DailyUidLimit > 0 {
		ret.MyQuota = &longWorkCs.Quota{
			Total: work.DailyUidLimit,
			Used:  taskStats.TodayTotal,
		}
	}

	// 全局配额
	if work.DailyTotalLimit > 0 {
		if taskStats.TodayAllUserTotal > (taskStats.Total * 10) {
			ret.GlobalQuota = &longWorkCs.Quota{
				Total: work.DailyTotalLimit,
				Used:  taskStats.Total,
			}
		}
	}

	return ret, nil
}

// 组装数据视图
func (b *workBusiness) BuildStatsData(ctx context.Context, workDetailData *longWorkCs.WorkDetailModelData) (ret *longWorkCs.TaskStatsData, err error) {
	if workDetailData == nil {
		return nil, fmt.Errorf("工作数据不能为空")
	}
	if workDetailData.Work == nil {
		return nil, fmt.Errorf("工作数据不能为空")
	}
	if workDetailData.WorkUser == nil {
		return nil, fmt.Errorf("用户不存在")
	}
	if workDetailData.TaskStats == nil {
		return nil, nil
	}

	var passRate float64
	if workDetailData.TaskStats.Total > 0 {
		passRate = cast.ToFloat64(workDetailData.TaskStats.PassRate) / cast.ToFloat64(workDetailData.TaskStats.Total)
	}

	ret = &longWorkCs.TaskStatsData{
		TodayTotal: workDetailData.TaskStats.TodayTotal,
		Total:      workDetailData.TaskStats.Total,
		Passed:     workDetailData.TaskStats.Passed,
		Rejected:   workDetailData.TaskStats.Rejected,
		Pending:    workDetailData.TaskStats.Pending,
		Discarded:  workDetailData.TaskStats.Discarded,
		PassRate:   passRate,
	}
	return ret, nil
}
