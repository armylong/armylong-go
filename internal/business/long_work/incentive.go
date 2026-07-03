package long_work

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"sync"
	"time"

	lwModel "github.com/armylong/armylong-go/internal/model/long_work"
)

// 任务结算金额计算
type incentiveBusiness struct{}

var IncentiveBusiness = &incentiveBusiness{}

// 任务激励结果
type TaskIncentive struct {
	BasePrice   string                  // 基础金额
	BonusPrice  string                  // 激励金额
	HitPolicies []lwModel.IncentiveItem // 命中的策略
}

// 任务结算金额计算 外层：查model + 调内层计算
func (b *incentiveBusiness) CalculateTaskIncentives(ctx context.Context, taskIds []int64) (map[int64]*TaskIncentive, error) {
	if len(taskIds) == 0 {
		return make(map[int64]*TaskIncentive), nil
	}

	// 1. 批量查任务详情
	tasks, err := lwModel.TbLongWorkUserTaskModel.ListByTaskIds(ctx, taskIds)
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
	groupTasks := make(map[groupKey][]*lwModel.TbLongWorkUserTask)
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
	works, err := lwModel.TbLongWorkModel.ListByWorkIds(ctx, workIds)
	if err != nil {
		return nil, fmt.Errorf("查询工作配置失败: %w", err)
	}
	workConfigs := make(map[int64]*lwModel.TbLongWork)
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
			dailyCounts, err := lwModel.TbLongWorkUserTaskModel.CountDailyByUidAndWorkId(ctx, k.Uid, k.WorkId)
			if err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = fmt.Errorf("查询每日完成数失败: %w", err)
				}
				mu.Unlock()
				return
			}
			totalCount, err := lwModel.TbLongWorkUserTaskModel.CountByUidAndWorkId(ctx, k.Uid, k.WorkId)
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
					BonusPrice: "0.00",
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
		groupResult := b.calculateIncentive(ctx, *work.IncentivePolicy, work.BasePrice, data.dailyCounts, data.totalCount, taskDates)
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
	policy lwModel.IncentivePolicy,
	basePrice string,
	dailyCounts map[string]int,
	totalCount int64,
	taskDates map[int64]string,
) map[int64]*TaskIncentive {
	result := make(map[int64]*TaskIncentive)

	// 按group分组
	groups := make(map[int][]lwModel.IncentiveItem)
	for _, item := range policy {
		groups[item.Group] = append(groups[item.Group], item)
	}

	// 每个日期命中的激励
	type dateHit struct {
		bonusPrice  float64
		hitPolicies []lwModel.IncentiveItem
	}
	dateHits := make(map[string]*dateHit)

	// 一次性奖励
	var lumpSumBonus float64
	var lumpSumPolicies []lwModel.IncentiveItem

	now := time.Now().Format("2006-01-02")

	for _, items := range groups {
		// 按Count降序排列，优先匹配高阈值
		sort.Slice(items, func(i, j int) bool {
			return items[i].Count > items[j].Count
		})

		// 收集每个日期命中的最高档 + 一次性奖励
		dateMatched := make(map[string]int) // date -> 命中的index
		var lumpSumMatched *lwModel.IncentiveItem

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
					if item.BonusType == lwModel.BonusTypeLumpSum {
						if lumpSumMatched == nil {
							lumpSumMatched = &items[idx]
						}
					}
					// 每条加成按总量命中的，应用到所有日期
					if item.BonusType == lwModel.BonusTypePerItem {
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
			bonus, _ := strconv.ParseFloat(item.Bonus, 64)
			if dh, ok := dateHits[date]; ok {
				dh.bonusPrice += bonus
				dh.hitPolicies = append(dh.hitPolicies, item)
			} else {
				dateHits[date] = &dateHit{
					bonusPrice:  bonus,
					hitPolicies: []lwModel.IncentiveItem{item},
				}
			}
		}

		// 汇总一次性奖励
		if lumpSumMatched != nil {
			bonus, _ := strconv.ParseFloat(lumpSumMatched.Bonus, 64)
			lumpSumBonus += bonus
			lumpSumPolicies = append(lumpSumPolicies, *lumpSumMatched)
		}
	}

	// 按任务日期分配激励
	for taskId, date := range taskDates {
		bonusPrice := "0.00"
		var hitPolicies []lwModel.IncentiveItem
		if dh, ok := dateHits[date]; ok {
			bonusPrice = fmt.Sprintf("%.2f", dh.bonusPrice)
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
			BasePrice:   "0.00",
			BonusPrice:  fmt.Sprintf("%.2f", lumpSumBonus),
			HitPolicies: lumpSumPolicies,
		}
	}

	return result
}
