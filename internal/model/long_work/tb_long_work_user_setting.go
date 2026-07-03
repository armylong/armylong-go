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
	Amount  string `json:"amount"`  // 打款金额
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
type TbLongWorkUserSetting struct {
	Uid              int64          `json:"uid" db:"pk"`       // 用户uid
	WorkId           int64          `json:"work_id" db:"pk"`   // 工作id
	SettlementAmount string         `json:"settlement_amount"` // 结算金额
	PaymentStatus    int            `json:"payment_status"`    // 打款状态: 0未打款 1部分打款 2已打款
	PaymentRecords   PaymentRecords `json:"payment_records"`   // 打款记录数组，只允许插入不允许删除
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
}

type tbLongWorkUserSettingModel struct{}

var TbLongWorkUserSettingModel = &tbLongWorkUserSettingModel{}

func init() {
	_ = TbLongWorkUserSettingModel.CreateTable()
}

func (m *tbLongWorkUserSettingModel) TableName() string {
	return "tb_long_work_user_setting"
}

// 建表
func (m *tbLongWorkUserSettingModel) CreateTable() error {
	sql := `
	CREATE TABLE IF NOT EXISTS tb_long_work_user_setting (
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
	return sqlite.DB.AutoMigrate(m.TableName(), &TbLongWorkUserSetting{})
}

// 新增
func (m *tbLongWorkUserSettingModel) Create(ctx context.Context, setting *TbLongWorkUserSetting) (int64, error) {
	return sqlite.DB.Insert(m.TableName(), setting)
}

// 按uid和workId查询
func (m *tbLongWorkUserSettingModel) GetByUidAndWorkId(ctx context.Context, uid, workId int64) (*TbLongWorkUserSetting, error) {
	var setting TbLongWorkUserSetting
	err := sqlite.DB.FindOne(m.TableName(), &setting, "uid = ? AND work_id = ?", uid, workId)
	if err != nil {
		return nil, err
	}
	return &setting, nil
}

// 更新
func (m *tbLongWorkUserSettingModel) Update(ctx context.Context, setting *TbLongWorkUserSetting) error {
	setting.UpdatedAt = time.Now()
	_, err := sqlite.DB.DB().Exec(
		"UPDATE tb_long_work_user_setting SET settlement_amount = ?, payment_status = ?, payment_records = ?, updated_at = ? WHERE uid = ? AND work_id = ?",
		setting.SettlementAmount, setting.PaymentStatus, setting.PaymentRecords, setting.UpdatedAt, setting.Uid, setting.WorkId,
	)
	return err
}

// 按uid查询所有配置
func (m *tbLongWorkUserSettingModel) ListByUid(ctx context.Context, uid int64) ([]*TbLongWorkUserSetting, error) {
	var settings []*TbLongWorkUserSetting
	err := sqlite.DB.Find(m.TableName(), &settings, "uid = ? ORDER BY work_id DESC", uid)
	return settings, err
}

// 按workId查询所有配置
func (m *tbLongWorkUserSettingModel) ListByWorkId(ctx context.Context, workId int64) ([]*TbLongWorkUserSetting, error) {
	var settings []*TbLongWorkUserSetting
	err := sqlite.DB.Find(m.TableName(), &settings, "work_id = ? ORDER BY uid DESC", workId)
	return settings, err
}

// 查询未打款的配置
func (m *tbLongWorkUserSettingModel) ListUnpaidByWorkId(ctx context.Context, workId int64) ([]*TbLongWorkUserSetting, error) {
	var settings []*TbLongWorkUserSetting
	err := sqlite.DB.Find(m.TableName(), &settings, "work_id = ? AND payment_status != ? ORDER BY uid DESC", workId, PaymentStatusComplete)
	return settings, err
}
