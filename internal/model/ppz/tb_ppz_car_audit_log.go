// Package ppz 提供拼拼车相关的数据模型
package ppz

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

type TbPpzCarAuditLog struct {
	AuditLogId  int64         `json:"audit_log_id" db:"pk"` // 审核日志ID（主键）
	AuditId     int64         `json:"audit_id"`             // 审核ID
	Uid         int64         `json:"uid"`                  // 用户ID
	CarId       int64         `json:"car_id"`               // 车辆ID
	AuditData   *CarAuditData `json:"audit_data"`           // 审核表的audit_data字段
	AuditStatus int           `json:"audit_status"`         // 审核表的audit_status字段
	AuditReason string        `json:"audit_reason"`         // 审核理由（新增字段）
	CreatedAt   time.Time     `json:"created_at"`           // 创建时间
	UpdatedAt   time.Time     `json:"updated_at"`           // 更新时间
}

type tbPpzCarAuditLogModel struct{}

var TbPpzCarAuditLogModel = &tbPpzCarAuditLogModel{}

func init() {
	_ = TbPpzCarAuditLogModel.CreateTable()
}

func (m *tbPpzCarAuditLogModel) TableName() string {
	return "tb_ppz_car_audit_log"
}

func (m *tbPpzCarAuditLogModel) CreateTable() error {
	sql := `
	CREATE TABLE IF NOT EXISTS tb_ppz_car_audit_log (
		audit_log_id INTEGER PRIMARY KEY AUTOINCREMENT,
		audit_id INTEGER NOT NULL,
		uid INTEGER NOT NULL,
		car_id INTEGER DEFAULT 0,
		audit_data TEXT NOT NULL,
		audit_status INTEGER NOT NULL,
		audit_reason TEXT DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := sqlite.DB.DB().Exec(sql)
	if err != nil {
		return err
	}
	return sqlite.DB.AutoMigrate(m.TableName(), &TbPpzCarAuditLog{})
}

func (m *tbPpzCarAuditLogModel) Create(log *TbPpzCarAuditLog) (int64, error) {
	return sqlite.DB.Insert(m.TableName(), log)
}

func (m *tbPpzCarAuditLogModel) GetById(auditLogId int64) (*TbPpzCarAuditLog, error) {
	var log TbPpzCarAuditLog
	log.AuditLogId = auditLogId
	err := sqlite.DB.GetByPkId(m.TableName(), &log)
	if err != nil {
		return nil, err
	}
	return &log, nil
}

func (m *tbPpzCarAuditLogModel) ListByAuditId(auditId int64) ([]*TbPpzCarAuditLog, error) {
	var logs []*TbPpzCarAuditLog
	err := sqlite.DB.Find(m.TableName(), &logs, "audit_id = ? ORDER BY created_at DESC", auditId)
	return logs, err
}

func (m *tbPpzCarAuditLogModel) ListByUid(uid int64, limit, offset int) ([]*TbPpzCarAuditLog, error) {
	var logs []*TbPpzCarAuditLog
	err := sqlite.DB.Find(m.TableName(), &logs, "uid = ? ORDER BY created_at DESC LIMIT ? OFFSET ?", uid, limit, offset)
	return logs, err
}

func (m *tbPpzCarAuditLogModel) CreateFromAudit(audit *TbPpzCarAudit) (int64, error) {
	log := &TbPpzCarAuditLog{
		AuditId:     audit.AuditId,
		Uid:         audit.Uid,
		CarId:       audit.CarId,
		AuditData:   audit.AuditData,
		AuditStatus: audit.AuditStatus,
		AuditReason: audit.AuditReason,
	}
	return m.Create(log)
}

func auditDataToString(data *CarAuditData) string {
	if data == nil {
		return "{}"
	}
	bytes, err := json.Marshal(data)
	if err != nil {
		return "{}"
	}
	return string(bytes)
}

func stringToAuditData(dataStr string) (*CarAuditData, error) {
	if dataStr == "" {
		return &CarAuditData{}, nil
	}
	var data CarAuditData
	err := json.Unmarshal([]byte(dataStr), &data)
	if err != nil {
		return nil, fmt.Errorf("解析audit_data失败: %w", err)
	}
	return &data, nil
}
