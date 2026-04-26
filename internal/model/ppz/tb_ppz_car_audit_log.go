// Package ppz 提供拼拼车相关的数据模型
package ppz

import (
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

// TbPpzCarAuditLog 车辆审核日志表结构
type TbPpzCarAuditLog struct {
	AuditLogId  int64     `json:"audit_log_id" db:"pk"` // 主键ID
	AuditId     int64     `json:"audit_id"`              // 审核ID
	Uid         int64     `json:"uid"`                   // 用户ID
	CarId       int64     `json:"car_id"`                // 车辆ID
	AuditData   string    `json:"audit_data"`            // 审核表的audit_data字段json
	AuditStatus int       `json:"audit_status"`          // 审核表的audit_status字段
	CreatedAt   time.Time `json:"created_at"`            // 创建时间
	UpdatedAt   time.Time `json:"updated_at"`            // 更新时间
}

type tbPpzCarAuditLogModel struct{}

var TbPpzCarAuditLogModel = &tbPpzCarAuditLogModel{}

func init() {
	_ = TbPpzCarAuditLogModel.CreateTable()
}

func (m *tbPpzCarAuditLogModel) TableName() string {
	return "tb_ppz_car_audit_log"
}

// CreateTable 创建车辆审核日志表
func (m *tbPpzCarAuditLogModel) CreateTable() error {
	sql := `
	CREATE TABLE IF NOT EXISTS tb_ppz_car_audit_log (
		audit_log_id INTEGER PRIMARY KEY AUTOINCREMENT,
		audit_id INTEGER NOT NULL,
		uid INTEGER NOT NULL,
		car_id INTEGER NOT NULL,
		audit_data TEXT NOT NULL,
		audit_status INTEGER NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := sqlite.DB.DB().Exec(sql)
	return err
}

// Create 新增车辆审核日志记录
func (m *tbPpzCarAuditLogModel) Create(log *TbPpzCarAuditLog) (int64, error) {
	log.CreatedAt = time.Now()
	log.UpdatedAt = time.Now()
	return sqlite.DB.Insert(m.TableName(), log)
}

// GetById 根据ID查询车辆审核日志记录
func (m *tbPpzCarAuditLogModel) GetById(auditLogId int64) (*TbPpzCarAuditLog, error) {
	var log TbPpzCarAuditLog
	log.AuditLogId = auditLogId
	err := sqlite.DB.GetByPkId(m.TableName(), &log)
	if err != nil {
		return nil, err
	}
	return &log, nil
}

// ListByAuditId 根据审核ID查询日志列表
func (m *tbPpzCarAuditLogModel) ListByAuditId(auditId int64) ([]*TbPpzCarAuditLog, error) {
	var logs []*TbPpzCarAuditLog
	err := sqlite.DB.Find(m.TableName(), &logs, "audit_id = ? ORDER BY created_at DESC", auditId)
	return logs, err
}

// ListByUid 根据用户ID查询日志列表
func (m *tbPpzCarAuditLogModel) ListByUid(uid int64) ([]*TbPpzCarAuditLog, error) {
	var logs []*TbPpzCarAuditLog
	err := sqlite.DB.Find(m.TableName(), &logs, "uid = ? ORDER BY created_at DESC", uid)
	return logs, err
}

// ListByCarId 根据车辆ID查询日志列表
func (m *tbPpzCarAuditLogModel) ListByCarId(carId int64) ([]*TbPpzCarAuditLog, error) {
	var logs []*TbPpzCarAuditLog
	err := sqlite.DB.Find(m.TableName(), &logs, "car_id = ? ORDER BY created_at DESC", carId)
	return logs, err
}
