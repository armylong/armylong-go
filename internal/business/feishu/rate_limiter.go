package feishu

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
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

const (
	apiKeyMediasUpload       = "medias_upload"        // 文件上传sdk
	apiKeyAppMeta            = "app_meta"             // 飞书表格 - 获取表格元数据
	apiKeyTablesList         = "tables_list"          // 飞书表格 - 表格列表
	apiKeyFields             = "fields"               // 飞书表格 - 列出字段
	apiKeyRecordsSearch      = "records/search"       // 飞书表格 - 记录查询
	apiKeyRecordsBatchGet    = "records/batch_get"    // 飞书表格 - 记录批量查询
	apiKeyRecordsBatchDelete = "records/batch_delete" // 飞书表格 - 记录批量删除
	apiKeyRecordsBatchCreate = "records/batch_create" // 飞书表格 - 记录批量创建
	apiKeyRecordsBatchUpdate = "records/batch_update" // 飞书表格 - 记录批量更新
	apiKeyRecordsCreate      = "records/create"       // 飞书表格 - 记录创建
	apiKeyRecordsUpdate      = "records/update"       // 飞书表格 - 记录更新
	apiKeyRecordsDelete      = "records/delete"       // 飞书表格 - 记录删除
	apiKeyUserSearch         = "user_search"          // 飞书用户 - 搜索
	apiKeyDefault            = "default"              // 默认限流
)

// feishuApiLimits 飞书各接口的限流配置
// key 为接口分组名，upload_all/prepare/part/finish 共享 medias_upload
var feishuApiLimits = map[string]limitConfig{
	apiKeyMediasUpload:       {qps: 5, burst: 5, daily: 10000},
	apiKeyAppMeta:            {qps: 20, burst: 20, daily: 0},
	apiKeyTablesList:         {qps: 20, burst: 20, daily: 0},
	apiKeyFields:             {qps: 10, burst: 10, daily: 0},
	apiKeyRecordsSearch:      {qps: 20, burst: 20, daily: 0},
	apiKeyRecordsBatchGet:    {qps: 20, burst: 20, daily: 0},
	apiKeyRecordsBatchDelete: {qps: 50, burst: 50, daily: 0},
	apiKeyRecordsBatchCreate: {qps: 50, burst: 50, daily: 0},
	apiKeyRecordsBatchUpdate: {qps: 50, burst: 50, daily: 0},
	apiKeyRecordsCreate:      {qps: 50, burst: 50, daily: 0},
	apiKeyRecordsUpdate:      {qps: 50, burst: 50, daily: 0},
	apiKeyRecordsDelete:      {qps: 50, burst: 50, daily: 0},
	apiKeyUserSearch:         {qps: 50, burst: 50, daily: 0},
	apiKeyDefault:            {qps: 50, burst: 50, daily: 0},
}

// apiMatchRule URL 匹配规则，按顺序匹配，先匹配到的优先
type apiMatchRule struct {
	key     string         // 限流器 key
	method  string         // HTTP 方法
	pattern *regexp.Regexp // 正则匹配公式
}

// apiMatchRules URL 匹配规则表（顺序敏感：具体的前面，宽泛的后面）
var apiMatchRules = []apiMatchRule{
	// 上传类
	{apiKeyMediasUpload, http.MethodPost, regexp.MustCompile(`^_upload_file_sdk$`)},
	{apiKeyMediasUpload, http.MethodPost, regexp.MustCompile(`^/open-apis/drive/v1/medias/upload_prepare$`)},
	{apiKeyMediasUpload, http.MethodPost, regexp.MustCompile(`^/open-apis/drive/v1/medias/upload_finish$`)},
	// 多维表格
	{apiKeyAppMeta, http.MethodGet, regexp.MustCompile(`^/open-apis/bitable/v1/apps/[^/]+$`)},
	{apiKeyTablesList, http.MethodGet, regexp.MustCompile(`^/open-apis/bitable/v1/apps/[^/]+/tables$`)},
	{apiKeyFields, http.MethodGet, regexp.MustCompile(`^/open-apis/bitable/v1/apps/[^/]+/tables/[^/]+/fields$`)},
	{apiKeyRecordsSearch, http.MethodPost, regexp.MustCompile(`^/open-apis/bitable/v1/apps/[^/]+/tables/[^/]+/records/search$`)},
	{apiKeyRecordsBatchGet, http.MethodPost, regexp.MustCompile(`^/open-apis/bitable/v1/apps/[^/]+/tables/[^/]+/records/batch_get$`)},
	{apiKeyRecordsBatchDelete, http.MethodPost, regexp.MustCompile(`^/open-apis/bitable/v1/apps/[^/]+/tables/[^/]+/records/batch_delete$`)},
	{apiKeyRecordsBatchCreate, http.MethodPost, regexp.MustCompile(`^/open-apis/bitable/v1/apps/[^/]+/tables/[^/]+/records/batch_create$`)},
	{apiKeyRecordsBatchUpdate, http.MethodPost, regexp.MustCompile(`^/open-apis/bitable/v1/apps/[^/]+/tables/[^/]+/records/batch_update$`)},
	{apiKeyRecordsCreate, http.MethodPost, regexp.MustCompile(`^/open-apis/bitable/v1/apps/[^/]+/tables/[^/]+/records$`)},
	{apiKeyRecordsUpdate, http.MethodPut, regexp.MustCompile(`^/open-apis/bitable/v1/apps/[^/]+/tables/[^/]+/records/[^/]+$`)},
	{apiKeyRecordsDelete, http.MethodDelete, regexp.MustCompile(`^/open-apis/bitable/v1/apps/[^/]+/tables/[^/]+/records/[^/]+$`)},
	// 通讯录
	{apiKeyUserSearch, http.MethodGet, regexp.MustCompile(`^/open-apis/search/v1/user$`)},
}

// matchApiPath 根据 api_path 和 method 匹配限流 key
func matchApiPath(apiPath, method string) string {
	for _, rule := range apiMatchRules {
		if !rule.pattern.MatchString(apiPath) {
			continue
		}
		if method != rule.method {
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
