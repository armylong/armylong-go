package long_work

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
)

// 任务结算金额计算
type incentiveBusiness struct{}

var IncentiveBusiness = &incentiveBusiness{}

// 任务激励结果
type TaskIncentive struct {
	BasePrice   int64                         // 基础金额*100
	BonusPrice  int64                         // 激励金额*100
	HitPolicies []longWorkModel.IncentiveItem // 命中的策略
}

// 任务结算金额计算 外层：查model + 调内层计算
func (b *incentiveBusiness) CalculateTaskIncentives(ctx context.Context, taskIds []int64) (map[int64]*TaskIncentive, error) {
	if len(taskIds) == 0 {
		return make(map[int64]*TaskIncentive), nil
	}

	// 1. 批量查任务详情
	tasks, err := longWorkModel.TbLongWorkTaskModel.ListByTaskIds(ctx, taskIds)
	if err != nil {
		return nil, fmt.Errorf("查询任务详情失败: %w", err)
	}

	if len(tasks) == 0 {
		return make(map[int64]*TaskIncentive), nil
	}

	// 2. 按uid+workId分组，每组查一次聚合数据
	type groupKey struct {
		Uid    int64
		WorkId int64
	}
	groupTasks := make(map[groupKey][]*longWorkModel.TbLongWorkTask)
	for _, t := range tasks {
		key := groupKey{Uid: t.Uid, WorkId: t.WorkId}
		groupTasks[key] = append(groupTasks[key], t)
	}

	// 3. 批量查工作配置
	workIdSet := make(map[int64]bool)
	for _, t := range tasks {
		workIdSet[t.WorkId] = true
	}
	workIds := make([]int64, 0, len(workIdSet))
	for id := range workIdSet {
		workIds = append(workIds, id)
	}
	works, err := longWorkModel.TbLongWorkModel.ListByWorkIds(ctx, workIds)
	if err != nil {
		return nil, fmt.Errorf("查询工作配置失败: %w", err)
	}
	workConfigs := make(map[int64]*longWorkModel.TbLongWork)
	for _, w := range works {
		workConfigs[w.WorkId] = w
	}

	// 4. 协程并发查询每组的聚合数据
	type groupData struct {
		dailyCounts map[string]int
		totalCount  int64
	}
	groupDataMap := make(map[groupKey]*groupData)
	var mu sync.Mutex
	var wg sync.WaitGroup
	var firstErr error

	for key := range groupTasks {
		wg.Add(1)
		go func(k groupKey) {
			defer wg.Done()
			dailyCounts, err := longWorkModel.TbLongWorkTaskModel.CountDailyByUidAndWorkId(ctx, k.Uid, k.WorkId)
			if err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = fmt.Errorf("查询每日完成数失败: %w", err)
				}
				mu.Unlock()
				return
			}
			totalCount, err := longWorkModel.TbLongWorkTaskModel.CountByUidAndWorkId(ctx, k.Uid, k.WorkId)
			if err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = fmt.Errorf("查询总完成数失败: %w", err)
				}
				mu.Unlock()
				return
			}
			mu.Lock()
			groupDataMap[k] = &groupData{dailyCounts: dailyCounts, totalCount: totalCount}
			mu.Unlock()
		}(key)
	}
	wg.Wait()

	if firstErr != nil {
		return nil, firstErr
	}

	// 5. 调内层计算
	result := make(map[int64]*TaskIncentive)
	for key, groupTaskList := range groupTasks {
		work := workConfigs[key.WorkId]
		if work == nil || work.IncentivePolicy == nil || len(*work.IncentivePolicy) == 0 {
			// 无激励策略，只返回基础金额
			for _, t := range groupTaskList {
				result[t.TaskId] = &TaskIncentive{
					BasePrice:  work.BasePrice,
					BonusPrice: 0,
				}
			}
			continue
		}

		data := groupDataMap[key]

		// 构建任务日期映射
		taskDates := make(map[int64]string, len(groupTaskList))
		for _, t := range groupTaskList {
			taskDates[t.TaskId] = t.CreatedAt.Format("2006-01-02")
		}

		// 调内层纯计算
		groupResult := b.calculateIncentive(ctx, work.IncentivePolicy, work.BasePrice, data.dailyCounts, data.totalCount, taskDates)
		for k, v := range groupResult {
			result[k] = v
		}
	}

	return result, nil
}

// 内层：纯计算，不依赖model
// policy: 激励策略, basePrice: 基础定价, dailyCounts: 每日完成数, totalCount: 总完成数, taskDates: 任务id->日期映射
// 返回 map[任务id]激励结果，task_id=0 为一次性奖励
func (b *incentiveBusiness) calculateIncentive(
	ctx context.Context,
	policy *longWorkModel.IncentivePolicy,
	basePrice int64,
	dailyCounts map[string]int,
	totalCount int64,
	taskDates map[int64]string,
) map[int64]*TaskIncentive {
	result := make(map[int64]*TaskIncentive)
	for taskId, _ := range taskDates {
		result[taskId] = &TaskIncentive{
			BasePrice:  basePrice,
			BonusPrice: 0,
		}
	}

	// 格式化激励结果：只返回生效的奖励政策
	policy = b.FormatIncentiveResult(ctx, policy)
	if policy == nil || len(*policy) == 0 {
		return result
	}

	// 按group分组
	groups := make(map[int][]longWorkModel.IncentiveItem)
	for _, item := range *policy {
		groups[item.Group] = append(groups[item.Group], item)
	}

	// 每个日期命中的激励
	type dateHit struct {
		bonusPrice  int64
		hitPolicies []longWorkModel.IncentiveItem
	}
	dateHits := make(map[string]*dateHit)

	// 一次性奖励
	var lumpSumBonus int64
	var lumpSumPolicies []longWorkModel.IncentiveItem

	now := time.Now().Format("2006-01-02")

	for _, items := range groups {
		// 按Count降序排列，优先匹配高阈值
		sort.Slice(items, func(i, j int) bool {
			return items[i].Count > items[j].Count
		})

		// 收集每个日期命中的最高档 + 一次性奖励
		dateMatched := make(map[string]int) // date -> 命中的index
		var lumpSumMatched *longWorkModel.IncentiveItem

		for idx, item := range items {
			// 日期过滤
			if item.StartDate != "" && item.StartDate > now {
				continue
			}
			if item.EndDate != "" && item.EndDate < now {
				continue
			}

			if item.CycleDays == 0 {
				// 按总量计算
				if totalCount >= int64(item.Count) {
					if item.BonusType == longWorkModel.BonusTypeLumpSum {
						if lumpSumMatched == nil {
							lumpSumMatched = &items[idx]
						}
					}
					// 每条加成按总量命中的，应用到所有日期
					if item.BonusType == longWorkModel.BonusTypePerItem {
						for date := range dailyCounts {
							if _, ok := dateMatched[date]; !ok {
								dateMatched[date] = idx
							}
						}
					}
				}
			} else {
				// 按周期计算
				for date, count := range dailyCounts {
					if _, ok := dateMatched[date]; ok {
						continue
					}
					// 日期过滤
					if item.StartDate != "" && item.StartDate > date {
						continue
					}
					if item.EndDate != "" && item.EndDate < date {
						continue
					}
					if count >= item.Count {
						dateMatched[date] = idx
					}
				}
			}
		}

		// 汇总每个日期的激励
		for date, matchedIdx := range dateMatched {
			item := items[matchedIdx]
			if dh, ok := dateHits[date]; ok {
				dh.bonusPrice += item.Bonus
				dh.hitPolicies = append(dh.hitPolicies, item)
			} else {
				dateHits[date] = &dateHit{
					bonusPrice:  item.Bonus,
					hitPolicies: []longWorkModel.IncentiveItem{item},
				}
			}
		}

		// 汇总一次性奖励
		if lumpSumMatched != nil {
			lumpSumBonus += lumpSumMatched.Bonus
			lumpSumPolicies = append(lumpSumPolicies, *lumpSumMatched)
		}
	}

	// 按任务日期分配激励
	for taskId, date := range taskDates {
		var bonusPrice int64 = 0
		var hitPolicies []longWorkModel.IncentiveItem
		if dh, ok := dateHits[date]; ok {
			bonusPrice = dh.bonusPrice
			hitPolicies = dh.hitPolicies
		}
		result[taskId] = &TaskIncentive{
			BasePrice:   basePrice,
			BonusPrice:  bonusPrice,
			HitPolicies: hitPolicies,
		}
	}

	// 一次性奖励放到 task_id=0
	if lumpSumBonus > 0 {
		result[0] = &TaskIncentive{
			BasePrice:   0,
			BonusPrice:  lumpSumBonus,
			HitPolicies: lumpSumPolicies,
		}
	}

	return result
}

// 格式化激励结果：只返回指定时间生效的奖励政策
func (b *incentiveBusiness) FormatIncentiveResult(ctx context.Context, incentivePolicy *longWorkModel.IncentivePolicy, atTime ...time.Time) *longWorkModel.IncentivePolicy {
	if incentivePolicy == nil {
		return nil
	}
	t := time.Now()
	if len(atTime) > 0 {
		t = atTime[0]
	}
	today := t.Format("2006-01-02")
	filtered := make(longWorkModel.IncentivePolicy, 0, len(*incentivePolicy))
	for _, item := range *incentivePolicy {
		if item.StartDate != "" && item.StartDate > today {
			continue // 未生效
		}
		if item.EndDate != "" && item.EndDate < today {
			continue // 已过期
		}
		filtered = append(filtered, item)
	}
	if len(filtered) == 0 {
		return nil
	}
	return &filtered
}

// 返回某时间点命中的激励政策
// atTime: 判断基准时间（进度卡传 now，结算卡传 task.submitted_at）
// statuses: 统计哪些状态的任务条数
func (b *incentiveBusiness) GetHitPolicies(ctx context.Context, uid, workId int64, incentivePolicy *longWorkModel.IncentivePolicy, atTime time.Time, statuses []int) []longWorkModel.IncentiveItem {
	if incentivePolicy == nil {
		return nil
	}

	// 按atTime过滤生效的激励政策
	filtered := b.FormatIncentiveResult(ctx, incentivePolicy, atTime)
	if filtered == nil || len(*filtered) == 0 {
		return nil
	}

	// 按group分组
	groups := make(map[int][]longWorkModel.IncentiveItem)
	for _, item := range *filtered {
		groups[item.Group] = append(groups[item.Group], item)
	}

	var hitPolicies []longWorkModel.IncentiveItem

	for _, items := range groups {
		// 按Count降序，优先匹配高阈值
		sort.Slice(items, func(i, j int) bool {
			return items[i].Count > items[j].Count
		})

		var perItemHit *longWorkModel.IncentiveItem // 命中的每条加成（最高档）
		var lumpSumHit *longWorkModel.IncentiveItem // 命中的一次性奖励（最高档）

		for idx, item := range items {
			var count int64
			var err error

			if item.CycleDays == 0 {
				// 按总量计算：查累计条数（不限时间）
				count, err = longWorkModel.TbLongWorkTaskModel.CountByUidWorkIdStatuses(ctx, uid, workId, statuses, "", "")
			} else {
				// 按周期计算：查周期内条数
				cycleStart := atTime.AddDate(0, 0, -(item.CycleDays - 1)).Format("2006-01-02")
				count, err = longWorkModel.TbLongWorkTaskModel.CountByUidWorkIdStatuses(ctx, uid, workId, statuses, cycleStart, atTime.Format("2006-01-02"))
			}
			if err != nil {
				continue
			}

			if count >= int64(item.Count) {
				if item.BonusType == longWorkModel.BonusTypePerItem && perItemHit == nil {
					perItemHit = &items[idx]
				}
				if item.BonusType == longWorkModel.BonusTypeLumpSum && lumpSumHit == nil {
					lumpSumHit = &items[idx]
				}
			}
		}

		if perItemHit != nil {
			hitPolicies = append(hitPolicies, *perItemHit)
		}
		if lumpSumHit != nil {
			hitPolicies = append(hitPolicies, *lumpSumHit)
		}
	}

	return hitPolicies
}

// 结算：逐条任务按提交时间算实际金额
// 返回 map[taskId]*TaskIncentive，task_id=0 为一次性奖励汇总
func (b *incentiveBusiness) CalculateSettlement(ctx context.Context, uid, workId int64, work *longWorkModel.TbLongWork, tasks []*longWorkModel.TbLongWorkTask) map[int64]*TaskIncentive {
	result := make(map[int64]*TaskIncentive)

	basePrice := work.BasePrice
	var policy *longWorkModel.IncentivePolicy
	if work.IncentivePolicy != nil && len(*work.IncentivePolicy) > 0 {
		policy = work.IncentivePolicy
	}

	// 一次性奖励去重：每个组只给一次
	lumpSumGiven := make(map[int]bool) // group -> 是否已给
	var totalLumpSum int64
	var lumpSumPolicies []longWorkModel.IncentiveItem

	// 按提交时间排序，逐条计算
	sortedTasks := make([]*longWorkModel.TbLongWorkTask, len(tasks))
	copy(sortedTasks, tasks)
	sort.Slice(sortedTasks, func(i, j int) bool {
		return sortedTasks[i].SubmittedAt.Before(sortedTasks[j].SubmittedAt)
	})

	for _, task := range sortedTasks {
		if policy == nil {
			result[task.TaskId] = &TaskIncentive{
				BasePrice:  basePrice,
				BonusPrice: 0,
			}
			continue
		}

		// 按任务提交时间算命中
		hitPolicies := b.GetHitPolicies(ctx, uid, workId, policy, task.SubmittedAt, []int{longWorkModel.TaskStatusPassed})

		var bonusPerItem int64
		for _, p := range hitPolicies {
			if p.BonusType == longWorkModel.BonusTypePerItem {
				bonusPerItem += p.Bonus
			}
		}

		result[task.TaskId] = &TaskIncentive{
			BasePrice:   basePrice,
			BonusPrice:  bonusPerItem,
			HitPolicies: hitPolicies,
		}

		// 一次性奖励：首次命中时给
		for _, p := range hitPolicies {
			if p.BonusType == longWorkModel.BonusTypeLumpSum && !lumpSumGiven[p.Group] {
				lumpSumGiven[p.Group] = true
				totalLumpSum += p.Bonus
				lumpSumPolicies = append(lumpSumPolicies, p)
			}
		}
	}

	// 一次性奖励汇总放到 task_id=0
	if totalLumpSum > 0 {
		result[0] = &TaskIncentive{
			BasePrice:   0,
			BonusPrice:  totalLumpSum,
			HitPolicies: lumpSumPolicies,
		}
	}

	return result
}
