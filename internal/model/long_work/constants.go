package long_work

// 用户状态
const (
	UserStatusNormal = 1 // 正常
	UserStatusBanned = 2 // 封禁
)

// 设备操作系统
const (
	OsDarwin = "darwin" // macOS
	OsLinux  = "linux"  // Linux
)

// 工作状态
const (
	WorkStatusWaiting  = 0 // 等待开始
	WorkStatusRunning  = 1 // 进行中
	WorkStatusFinished = 2 // 工作已结束
	WorkStatusArchived = 3 // 已打款并封存
	WorkStatusDeleted  = 4 // 删除
)

// 是否需要试标
const (
	TrialNotNeeded = 0 // 不需要试标
	TrialNeeded    = 1 // 需要试标
)

// 打款状态
const (
	PaymentStatusNone     = 0 // 未打款
	PaymentStatusPartial  = 1 // 部分打款
	PaymentStatusComplete = 2 // 已打款
)

// 打款渠道
const (
	PaymentChannelOffline = 0 // 线下
)

// 奖励类型
const (
	BonusTypePerItem = 0 // 每条加成（每条+X元）
	BonusTypeLumpSum = 1 // 一次性奖励（达标后奖励X元）
)

// 任务状态 0用户提交 1系统提交 2审核通过 3审核驳回 4废弃
const (
	TaskStatusNew          = 0 // 刚创建的新任务
	TaskStatusUserSubmit   = 1 // 用户提交
	TaskStatusSystemSubmit = 2 // 系统提交
	TaskStatusPassed       = 3 // 审核通过
	TaskStatusRejected     = 4 // 审核驳回
	TaskStatusDiscarded    = 5 // 废弃
)
