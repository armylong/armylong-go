// Package ppz 提供拼拼车相关的数据模型
package ppz

import (
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

// 审核状态常量
const (
	AuditStatusDeleted  = 0 // 删除
	AuditStatusPending  = 1 // 待审核
	AuditStatusApproved = 2 // 已审核
	AuditStatusRejected = 3 // 已驳回
)

// TbPpzCarAudit 车辆审核表结构
type TbPpzCarAudit struct {
	AuditId     int64     `json:"audit_id" db:"pk"`    // 主键ID
	Uid         int64     `json:"uid"`                 // 用户ID
	CarId       int64     `json:"car_id"`              // 车辆ID
	AuditData   string    `json:"audit_data"`          // 提交的车辆数据json
	AuditStatus int       `json:"audit_status"`        // 审核状态: 0删除, 1待审核, 2已审核, 3已驳回
	CreatedAt   time.Time `json:"created_at"`          // 创建时间
	UpdatedAt   time.Time `json:"updated_at"`          // 更新时间
}

type tbPpzCarAuditModel struct{}

var TbPpzCarAuditModel = &tbPpzCarAuditModel{}

func init() {
	_ = TbPpzCarAuditModel.CreateTable()
}

func (m *tbPpzCarAuditModel) TableName() string {
	return "tb_ppz_car_audit"
}

// CreateTable 创建车辆审核表
func (m *tbPpzCarAuditModel) CreateTable() error {
	sql := `
	CREATE TABLE IF NOT EXISTS tb_ppz_car_audit (
		audit_id INTEGER PRIMARY KEY AUTOINCREMENT,
		uid INTEGER NOT NULL,
		car_id INTEGER NOT NULL,
		audit_data TEXT NOT NULL,
		audit_status INTEGER DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := sqlite.DB.DB().Exec(sql)
	return err
}

// Create 新增车辆审核记录
func (m *tbPpzCarAuditModel) Create(audit *TbPpzCarAudit) (int64, error) {
	audit.AuditStatus = AuditStatusPending
	audit.CreatedAt = time.Now()
	audit.UpdatedAt = time.Now()
	return sqlite.DB.Insert(m.TableName(), audit)
}

// GetById 根据ID查询车辆审核记录
func (m *tbPpzCarAuditModel) GetById(auditId int64) (*TbPpzCarAudit, error) {
	var audit TbPpzCarAudit
	audit.AuditId = auditId
	err := sqlite.DB.GetByPkId(m.TableName(), &audit)
	if err != nil {
		return nil, err
	}
	return &audit, nil
}

// GetByUidAndId 根据用户ID和审核ID查询（用于权限校验）
func (m *tbPpzCarAuditModel) GetByUidAndId(uid, auditId int64) (*TbPpzCarAudit, error) {
	var audit TbPpzCarAudit
	err := sqlite.DB.FindOne(m.TableName(), &audit, "uid = ? AND audit_id = ?", uid, auditId)
	if err != nil {
		return nil, err
	}
	return &audit, nil
}

// ListByUid 查询用户的车辆审核列表
// auditStatus: 可选筛选条件，0表示查询所有
func (m *tbPpzCarAuditModel) ListByUid(uid int64, auditStatus int) ([]*TbPpzCarAudit, error) {
	var audits []*TbPpzCarAudit
	var err error

	if auditStatus == 0 {
		err = sqlite.DB.Find(m.TableName(), &audits, "uid = ? AND audit_status > 0 ORDER BY created_at DESC", uid)
	} else {
		err = sqlite.DB.Find(m.TableName(), &audits, "uid = ? AND audit_status = ? ORDER BY created_at DESC", uid, auditStatus)
	}

	return audits, err
}

// Update 更新车辆审核信息
func (m *tbPpzCarAuditModel) Update(audit *TbPpzCarAudit) error {
	audit.UpdatedAt = time.Now()
	return sqlite.DB.UpdateByPkId(m.TableName(), audit)
}

// Delete 删除车辆审核记录（软删除）
func (m *tbPpzCarAuditModel) Delete(auditId int64) error {
	audit, err := m.GetById(auditId)
	if err != nil {
		return err
	}
	audit.AuditStatus = AuditStatusDeleted
	audit.UpdatedAt = time.Now()
	return m.Update(audit)
}

// GetByCarId 根据车辆ID查询审核记录
func (m *tbPpzCarAuditModel) GetByCarId(carId int64) (*TbPpzCarAudit, error) {
	var audit TbPpzCarAudit
	err := sqlite.DB.FindOne(m.TableName(), &audit, "car_id = ? ORDER BY created_at DESC LIMIT 1", carId)
	if err != nil {
		return nil, err
	}
	return &audit, nil
}
