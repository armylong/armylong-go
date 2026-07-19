package long_work

import (
	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
)

// 工作列表-请求
type AdminWorkListRequest struct {
	Page  int `json:"page" form:"page"`   // 页码
	Limit int `json:"limit" form:"limit"` // 每页数量
}

// 工作列表-响应
type AdminWorkListResponse struct {
	List  []*longWorkModel.TbLongWork `json:"list" form:"list"`   // 工作列表
	Total int64                       `json:"total" form:"total"` // 总工作数
}

// 新建/更新工作-请求
type SaveWorkRequest struct {
	Work longWorkModel.TbLongWork `json:"work" form:"work"` // 工作
}

// #################################### 工作详情页 ####################################
// 工作详情-请求
type WorkDetailRequest struct {
	WorkID int64 `json:"work_id" form:"work_id"` // 工作ID
}

// 工作详情-响应
type WorkDetailResponse struct {
	Work        *WorkDetail       `json:"work" form:"work"` // 工作本体（定价卡用，价格脱敏）
	Progress    *ProgressData     `json:"progress"`         // 进度卡
	TaskStats   *TaskStatsData    `json:"task_stats"`       // 工作数据卡
	Settlement  *SettlementData   `json:"settlement"`       // 结算卡（nil=不渲染）
	Leaderboard []LeaderboardItem `json:"leaderboard"`      // 排行榜（空=不渲染）
}

type WorkDetailModelData struct {
	Work      *longWorkModel.TbLongWork
	WorkUser  *longWorkModel.TbLongWorkUser
	TaskStats *TaskStatsData
}

// 工作详情
type WorkDetail struct {
	WorkId          int64                          `json:"work_id" db:"pk"`   // 工作id，自增主键
	Name            string                         `json:"name"`              // 工作名称
	BasePrice       int64                          `json:"base_price"`        // 基础定价（给工人的价格）(单位: 分)
	IncentivePolicy *longWorkModel.IncentivePolicy `json:"incentive_policy"`  // 激励策略
	NeedTrial       int                            `json:"need_trial"`        // 是否需要试标: 0不需要 1需要
	DailyTotalLimit int64                          `json:"daily_total_limit"` // 每天允许的总提交条数，0=不限制
	DailyUidLimit   int64                          `json:"daily_uid_limit"`   // 每天每个uid允许的提交条数，0=不限制
	Description     string                         `json:"description"`       // 工作说明（Markdown格式）
	Status          int                            `json:"status"`            // 工作状态 0=待开始 1=进行中 2=已结束 3=已打款并封存 4=已删除
}

// 进度卡
type ProgressData struct {
	TotalEstimate        int64  `json:"total_estimate"`         // 累计收益（分）
	TotalEstimateFormula string `json:"total_estimate_formula"` // 累计收益（计算公式）
	TodayEstimate        int64  `json:"today_estimate"`         // 今日预估收益（分）
	TodayEstimateFormula string `json:"today_estimate_formula"` // 今日预估收益(计算公式)
	MyQuota              *Quota `json:"my_quota"`               // 我的配额（nil=daily_uid_limit=0）
	GlobalQuota          *Quota `json:"global_quota"`           // 全局配额（nil=daily_total_limit=0）
}

type Quota struct {
	Used  int64 `json:"used"`  // 已用
	Total int64 `json:"total"` // 总额
}

// 工作数据卡
type TaskStatsData struct {
	TodayAllUserTotal int64   `json:"today_all_user_total"` // 今日提交（所有用户）
	TodayTotal        int64   `json:"today_total"`          // 今日提交（当前用户）
	Total             int64   `json:"total"`                // 累计提交（当前用户）
	Passed            int64   `json:"passed"`               // 审核通过(2)
	Rejected          int64   `json:"rejected"`             // 审核驳回(3)
	Pending           int64   `json:"pending"`              // 待审(1)
	Discarded         int64   `json:"discarded"`            // 废弃(4)
	PassRate          float64 `json:"pass_rate"`            // 通过率%（通过/累计）
}

// 结算卡（settlement_amount=0 时整个返回 nil）
type SettlementData struct {
	TotalAmount   int64 `json:"total_amount"`   // 结算总额（分）
	LumpSumBonus  int64 `json:"lump_sum_bonus"` // 含一次性奖励（分，0=无lumpsum档则前端隐藏这行）
	PaymentStatus int   `json:"payment_status"` // 0未1部分2已
	PaidAmount    int64 `json:"paid_amount"`    // 已打款（payment_records累加）
}

// 排行榜（榜单<10人时返回空数组，前端不渲染卡片）
type LeaderboardItem struct {
	Rank    int    `json:"rank"`    // 1-10
	Uid     int64  `json:"uid"`     // 前端对比当前uid高亮
	Name    string `json:"name"`    // 用户名
	Count   int64  `json:"count"`   // 审核通过条数
	Earning int64  `json:"earning"` // 预估收益（分）
}

// #################################### 工作详情页 ####################################

// #################################### 任务列表 ####################################
type GetWorkTasksRequest struct {
	WorkId int64 `json:"work_id" form:"work_id"` // 工作ID
}
type GetWorkTasksResponse struct {
	List []*longWorkModel.TbLongWorkTask `json:"list"` // 任务列表
}

type CreateTaskRequest struct {
	WorkId int64 `json:"work_id" form:"work_id"` // 工作ID
}

type DeleteTaskRequest struct {
	WorkId      int64 `json:"work_id" form:"work_id"`           // 工作ID
	TaskId      int64 `json:"task_id" form:"task_id"`           // 任务ID
	LocalDelete bool  `json:"local_delete" form:"local_delete"` // 是否同时删除本地数据
}

type TaskRequest struct {
	WorkId int64 `json:"work_id" form:"work_id"` // 工作ID
	TaskId int64 `json:"task_id" form:"task_id"` // 任务ID
}

type UpdateTaskLocalPathRequest struct {
	TaskId    int64  `json:"task_id" form:"task_id"`       // 任务ID
	LocalPath string `json:"local_path" form:"local_path"` // 本地本地路径
}

// #################################### 任务列表 ####################################
