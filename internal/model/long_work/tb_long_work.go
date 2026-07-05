package long_work

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"reflect"
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

// 工作显示字段配置
type WorkDisplayField struct {
	Key   string `json:"key"`   // 字段key
	Label string `json:"label"` // 字段显示名
}

// 工作显示字段配置列表
type WorkDisplayFields []WorkDisplayField

func (d *WorkDisplayFields) Value() (driver.Value, error) {
	if d == nil {
		return nil, nil // 返回 nil，数据库存 NULL
	}
	return json.Marshal(d)
}

func (d *WorkDisplayFields) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("cannot scan %T into WorkDisplayFields", value)
	}
	return json.Unmarshal(bytes, d)
}

// 激励策略条目  同组(group)内只命中最高档，不同组AND叠加
type IncentiveItem struct {
	StartDate string `json:"start_date"` // 开始日期
	EndDate   string `json:"end_date"`   // 结束日期，空=永远生效
	CycleDays int    `json:"cycle_days"` // 计算周期天数，0=按总量计算
	Count     int    `json:"count"`      // 期间完成条数阈值
	BonusType int    `json:"bonus_type"` // 奖励类型: 0每条加成 1一次性奖励
	Bonus     int    `json:"bonus"`      // 奖励金额(单位: 分)
	Group     int    `json:"group"`      // 分组，同组内只命中最高档，不同组AND叠加，默认0
}

// 激励策略列表
type IncentivePolicy []IncentiveItem

func (p *IncentivePolicy) Value() (driver.Value, error) {
	if p == nil {
		return nil, nil // 返回 nil，数据库存 NULL
	}
	return json.Marshal(p)
}

func (p *IncentivePolicy) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("cannot scan %T into IncentivePolicy", value)
	}
	return json.Unmarshal(bytes, p)
}

type NeedAccess []string

func (n *NeedAccess) Value() (driver.Value, error) {
	if n == nil {
		return nil, nil
	}
	return json.Marshal(n)
}

func (n *NeedAccess) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("cannot scan %T into NeedAccess", value)
	}
	return json.Unmarshal(bytes, n)
}

// 工作
type TbLongWork struct {
	WorkId          int64              `json:"work_id" db:"pk"`   // 工作id，自增主键
	Name            string             `json:"name"`              // 工作名称
	FeishuBaseToken string             `json:"feishu_base_token"` // 飞书多维表格base token
	FeishuTableId   string             `json:"feishu_table_id"`   // 飞书多维表格table id
	DisplayFields   *WorkDisplayFields `json:"display_fields"`    // 前端展示的字段配置
	RealPrice       int                `json:"real_price"`        // 真实定价（甲方给的价格）(单位: 分)
	BasePrice       int                `json:"base_price"`        // 基础定价（给工人的价格）(单位: 分)
	IncentivePolicy *IncentivePolicy   `json:"incentive_policy"`  // 激励策略
	NeedTrial       int                `json:"need_trial"`        // 是否需要试标: 0不需要 1需要
	DailyTotalLimit int                `json:"daily_total_limit"` // 每天允许的总提交条数，0=不限制
	DailyUidLimit   int                `json:"daily_uid_limit"`   // 每天每个uid允许的提交条数，0=不限制
	DetailUrl       string             `json:"detail_url"`        // 当前工作的任务详情链接地址
	NeedAccess      *NeedAccess        `json:"need_access"`       // 需要的权限 如 ["github"]
	Description     string             `json:"description"`       // 工作说明（Markdown格式）
	Status          int                `json:"status"`            // 工作状态: 0等待开始 1进行中 2工作已结束 3已打款并封存 4删除
	CreatedAt       time.Time          `json:"created_at"`
	UpdatedAt       time.Time          `json:"updated_at"`
}

type tbLongWorkModel struct{}

var TbLongWorkModel = &tbLongWorkModel{}

func init() {
	_ = TbLongWorkModel.CreateTable()
}

func (m *tbLongWorkModel) TableName() string {
	return "tb_long_work"
}

// 建表
func (m *tbLongWorkModel) CreateTable() error {
	sql := `
	CREATE TABLE IF NOT EXISTS tb_long_work (
		work_id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		feishu_base_token TEXT NOT NULL,
		feishu_table_id TEXT NOT NULL,
		display_fields TEXT,
		real_price INTEGER NOT NULL,
		base_price INTEGER NOT NULL,
		incentive_policy TEXT,
		need_trial INTEGER NOT NULL DEFAULT 0,
		daily_total_limit INTEGER NOT NULL DEFAULT 0,
		daily_uid_limit INTEGER NOT NULL DEFAULT 0,
		detail_url TEXT,
		need_access TEXT,
		description TEXT,
		status INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := sqlite.DB.DB().Exec(sql)
	if err != nil {
		return err
	}
	return sqlite.DB.AutoMigrate(m.TableName(), &TbLongWork{})
}

// 新增
func (m *tbLongWorkModel) Create(ctx context.Context, work *TbLongWork) (int64, error) {
	return sqlite.DB.Insert(m.TableName(), work)
}

// 按id查询
func (m *tbLongWorkModel) GetByWorkId(ctx context.Context, workId int64) (*TbLongWork, error) {
	var work TbLongWork
	work.WorkId = workId
	err := sqlite.DB.GetByPkId(m.TableName(), &work)
	if err != nil {
		return nil, err
	}
	return &work, nil
}

// 更新
func (m *tbLongWorkModel) Update(ctx context.Context, work *TbLongWork) error {
	work.UpdatedAt = time.Now()
	return sqlite.DB.UpdateByPkId(m.TableName(), work)
}

// 删除（软删除）
func (m *tbLongWorkModel) Delete(ctx context.Context, workId int64) error {
	work, err := m.GetByWorkId(ctx, workId)
	if err != nil {
		return err
	}
	work.Status = WorkStatusDeleted
	return m.Update(ctx, work)
}

// 查询所有未删除的工作
func (m *tbLongWorkModel) List(ctx context.Context) ([]*TbLongWork, error) {
	var works []*TbLongWork
	err := sqlite.DB.Find(m.TableName(), &works, "status not in (?, ?) ORDER BY work_id DESC", WorkStatusWaiting, WorkStatusDeleted)
	return works, err
}

// 分页查询工作，默认按主键倒排
func (m *tbLongWorkModel) FindPage(ctx context.Context, offset, limit int, where string, args []any, orderBy string) ([]*TbLongWork, int64, error) {
	if orderBy == "" {
		pk, _ := sqlite.DB.GetPrimaryKey(reflect.ValueOf(TbLongWork{}))
		orderBy = pk + " DESC"
	}
	var works []*TbLongWork
	total, err := sqlite.DB.FindPage(m.TableName(), &works, offset, limit, where, args, orderBy)
	return works, total, err
}

// 查询进行中的工作
func (m *tbLongWorkModel) ListRunning(ctx context.Context) ([]*TbLongWork, error) {
	var works []*TbLongWork
	err := sqlite.DB.Find(m.TableName(), &works, "status = ? ORDER BY work_id DESC", WorkStatusRunning)
	return works, err
}

// 按workId列表批量查询
func (m *tbLongWorkModel) ListByWorkIds(ctx context.Context, workIds []int64) ([]*TbLongWork, error) {
	if len(workIds) == 0 {
		return nil, nil
	}
	pkIds := make([]any, len(workIds))
	for i, id := range workIds {
		pkIds[i] = id
	}
	var works []*TbLongWork
	if err := sqlite.DB.GetByPkIds(m.TableName(), &works, pkIds); err != nil {
		return nil, err
	}
	return works, nil
}
