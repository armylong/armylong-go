package feishu

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/time/rate"
)

// feishuLimiter 飞书接口限流器
type feishuLimiter struct {
	limiter *rate.Limiter // QPS 令牌桶
	daily   int64         // 每日上限，0 表示不限
	count   atomic.Int64  // 当日已用次数
	day     atomic.Int64  // 当前日期戳（天）
}

// limitConfig 限流配置
type limitConfig struct {
	qps   rate.Limit // 每秒允许次数
	burst int        // 桶大小（允许突发）
	daily int64      // 每日上限，0 表示不限
}

// feishuApiLimits 飞书各接口的限流配置
// key 为接口分组名，upload_all/prepare/part/finish 共享 medias_upload
var feishuApiLimits = map[string]limitConfig{
	"medias_upload":        {qps: 5, burst: 5, daily: 10000}, // 文件上传sdk
	"records/search":       {qps: 20, burst: 20, daily: 0},   // 飞书表格 - 记录查询
	"records/batch_get":    {qps: 20, burst: 20, daily: 0},   // 飞书表格 - 记录批量查询
	"records/batch_delete": {qps: 50, burst: 50, daily: 0},   // 飞书表格 - 记录批量删除
	"records/create":       {qps: 50, burst: 50, daily: 0},   // 飞书表格 - 记录创建
	"records/update":       {qps: 50, burst: 50, daily: 0},   // 飞书表格 - 记录更新
	"records/delete":       {qps: 50, burst: 50, daily: 0},   // 飞书表格 - 记录删除
	"fields":               {qps: 10, burst: 10, daily: 0},   // 飞书表格 - 列出字段
	"tables_list":          {qps: 20, burst: 20, daily: 0},   // 飞书表格 - 表格列表
	"user_search":          {qps: 50, burst: 50, daily: 0},   // 飞书用户 - 搜索
	"default":              {qps: 50, burst: 50, daily: 0},   // 默认限流
}

// apiMatchRule URL 匹配规则，按顺序匹配，先匹配到的优先
type apiMatchRule struct {
	contains string // 路径包含的字符串
	method   string // HTTP 方法，空表示不限
	key      string // 限流器 key
}

// apiMatchRules URL 匹配规则表（顺序敏感：具体的前面，宽泛的后面）
var apiMatchRules = []apiMatchRule{
	// 上传类（medias/upload_prepare、medias/upload_finish、media/upload_prepare 前端单数）
	{"upload_prepare", "", "medias_upload"},
	{"upload_finish", "", "medias_upload"},
	// records 子接口（具体的在前）
	{"records/search", "", "records/search"},
	{"records/batch_get", "", "records/batch_get"},
	{"records/batch_delete", "", "records/batch_delete"},
	// records 通用（按 method 区分）
	{"records", "POST", "records/create"},
	{"records", "PUT", "records/update"},
	{"records", "DELETE", "records/delete"},
	// 其他
	{"fields", "", "fields"},
	{"tables", "GET", "tables_list"},
	{"search/v1/user", "", "user_search"},
}

// matchApiPath 根据 api_path 和 method 匹配限流 key
func matchApiPath(apiPath, method string) string {
	upperMethod := strings.ToUpper(method)
	for _, rule := range apiMatchRules {
		if !strings.Contains(apiPath, rule.contains) {
			continue
		}
		if rule.method != "" && upperMethod != rule.method {
			continue
		}
		return rule.key
	}
	return "default"
}

// 全局限流器池：key = "appId_接口分组"
var limiters sync.Map

// getLimiter 获取或创建限流器
func getLimiter(appId, apiGroup string) *feishuLimiter {
	key := fmt.Sprintf("%s_%s", appId, apiGroup)
	val, _ := limiters.LoadOrStore(key, newFeishuLimiter(apiGroup))
	return val.(*feishuLimiter)
}

// newFeishuLimiter 根据接口分组创建限流器
func newFeishuLimiter(apiGroup string) *feishuLimiter {
	cfg, ok := feishuApiLimits[apiGroup]
	if !ok {
		cfg = feishuApiLimits["default"]
	}
	return &feishuLimiter{
		limiter: rate.NewLimiter(cfg.qps, cfg.burst),
		daily:   cfg.daily,
	}
}

// Wait 等待限流器放行，QPS + 每日限额双重控制
func (r *feishuLimiter) Wait(ctx context.Context) error {
	// 1. QPS 限流：阻塞等令牌
	if err := r.limiter.Wait(ctx); err != nil {
		return fmt.Errorf("请求排队超时: %w", err)
	}

	// 2. 每日限流：跨天重置，超限拒绝
	if r.daily > 0 {
		today := time.Now().Unix() / 86400
		if today != r.day.Load() {
			r.day.Store(today)
			r.count.Store(0)
		}
		if r.count.Add(1) > r.daily {
			return errors.New("今日额度已用完")
		}
	}

	return nil
}

// WaitFeishuLimit 飞书 API 限流入口（业务方调用）
// appId: 飞书应用 ID
// apiPath: 飞书 API 路径（如 /open-apis/bitable/v1/apps/xxx/tables/yyy/records/search）
// method: HTTP 方法（GET/POST/PUT/DELETE）
func WaitFeishuLimit(ctx context.Context, appId, apiPath, method string) error {
	apiGroup := matchApiPath(apiPath, method)
	fl := getLimiter(appId, apiGroup)
	return fl.Wait(ctx)
}

// WaitFeishuUploadLimit 飞书上传接口限流入口（SDK 调用专用，直接写死 medias_upload）
// appId: 飞书应用 ID
func WaitFeishuUploadLimit(ctx context.Context, appId string) error {
	fl := getLimiter(appId, "medias_upload")
	return fl.Wait(ctx)
}
