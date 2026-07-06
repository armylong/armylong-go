package long_work

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

// 打款记录
type PaymentRecord struct {
	Amount  int64  `json:"amount"`  // 打款金额，单位分
	Channel int    `json:"channel"` // 打款渠道: 0线下
	Remark  string `json:"remark"`  // 备注
	PaidAt  string `json:"paid_at"` // 打款时间
}

// 打款记录列表
type PaymentRecords []PaymentRecord

func (r PaymentRecords) Value() (driver.Value, error) {
	return json.Marshal(r)
}

func (r *PaymentRecords) Scan(value interface{}) error {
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
		return fmt.Errorf("cannot scan %T into PaymentRecords", value)
	}
	return json.Unmarshal(bytes, r)
}

// 用户工作配置
type TbLongWorkUw struct {
	Uid              int64          `json:"uid" db:"pk"`       // 用户uid
	WorkId           int64          `json:"work_id" db:"pk"`   // 工作id
	SettlementAmount string         `json:"settlement_amount"` // 结算金额
	PaymentStatus    int            `json:"payment_status"`    // 打款状态: 0未打款 1部分打款 2已打款
	PaymentRecords   PaymentRecords `json:"payment_records"`   // 打款记录数组，只允许插入不允许删除
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
}

type tbLongWorkUwModel struct{}

var TbLongWorkUwModel = &tbLongWorkUwModel{}

func init() {
	_ = TbLongWorkUwModel.CreateTable()
}

func (m *tbLongWorkUwModel) TableName() string {
	return "tb_long_work_uw"
}

// 建表
func (m *tbLongWorkUwModel) CreateTable() error {
	sql := `
	CREATE TABLE IF NOT EXISTS tb_long_work_uw (
		uid INTEGER NOT NULL,
		work_id INTEGER NOT NULL,
		settlement_amount TEXT NOT NULL DEFAULT '0.00',
		payment_status INTEGER NOT NULL DEFAULT 0,
		payment_records TEXT NOT NULL DEFAULT '[]',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (uid, work_id)
	)
	`
	_, err := sqlite.DB.DB().Exec(sql)
	if err != nil {
		return err
	}
	return sqlite.DB.AutoMigrate(m.TableName(), &TbLongWorkUw{})
}

// 新增
func (m *tbLongWorkUwModel) Create(ctx context.Context, setting *TbLongWorkUw) (int64, error) {
	return sqlite.DB.Insert(m.TableName(), setting)
}

// 按uid和workId查询
func (m *tbLongWorkUwModel) GetByUidAndWorkId(ctx context.Context, uid, workId int64) (*TbLongWorkUw, error) {
	var setting TbLongWorkUw
	err := sqlite.DB.FindOne(m.TableName(), &setting, "uid = ? AND work_id = ?", uid, workId)
	if err != nil {
		return nil, err
	}
	return &setting, nil
}

// 更新
func (m *tbLongWorkUwModel) Update(ctx context.Context, setting *TbLongWorkUw) error {
	setting.UpdatedAt = time.Now()
	_, err := sqlite.DB.DB().Exec(
		"UPDATE tb_long_work_uw SET settlement_amount = ?, payment_status = ?, payment_records = ?, updated_at = ? WHERE uid = ? AND work_id = ?",
		setting.SettlementAmount, setting.PaymentStatus, setting.PaymentRecords, setting.UpdatedAt, setting.Uid, setting.WorkId,
	)
	return err
}

// 按uid查询所有配置
func (m *tbLongWorkUwModel) ListByUid(ctx context.Context, uid int64) ([]*TbLongWorkUw, error) {
	var settings []*TbLongWorkUw
	err := sqlite.DB.Find(m.TableName(), &settings, "uid = ? ORDER BY work_id DESC", uid)
	return settings, err
}

// 按workId查询所有配置
func (m *tbLongWorkUwModel) ListByWorkId(ctx context.Context, workId int64) ([]*TbLongWorkUw, error) {
	var settings []*TbLongWorkUw
	err := sqlite.DB.Find(m.TableName(), &settings, "work_id = ? ORDER BY uid DESC", workId)
	return settings, err
}

// 查询未打款的配置
func (m *tbLongWorkUwModel) ListUnpaidByWorkId(ctx context.Context, workId int64) ([]*TbLongWorkUw, error) {
	var settings []*TbLongWorkUw
	err := sqlite.DB.Find(m.TableName(), &settings, "work_id = ? AND payment_status != ? ORDER BY uid DESC", workId, PaymentStatusComplete)
	return settings, err
}
