// Package ppz 提供拼拼车相关的业务逻辑
package ppz

import (
	"encoding/json"
	"time"

	"github.com/armylong/armylong-go/internal/model/ppz"
)

// CreateCarAudit 创建车辆审核记录
func CreateCarAudit(uid, carId int64, auditData map[string]interface{}) (int64, error) {
	// 将审核数据转换为JSON字符串
	dataJSON, err := json.Marshal(auditData)
	if err != nil {
		return 0, err
	}

	// 创建审核记录
	audit := &ppz.TbPpzCarAudit{
		Uid:       uid,
		CarId:     carId,
		AuditData: string(dataJSON),
		AuditStatus: ppz.AuditStatusPending,
	}

	auditId, err := ppz.TbPpzCarAuditModel.Create(audit)
	if err != nil {
		return 0, err
	}

	// 记录审核日志
	_, err = CreateCarAuditLog(auditId, uid, carId, string(dataJSON), ppz.AuditStatusPending)
	if err != nil {
		return 0, err
	}

	return auditId, nil
}

// CreateCarAuditLog 创建车辆审核日志记录
func CreateCarAuditLog(auditId, uid, carId int64, auditData string, auditStatus int) (int64, error) {
	log := &ppz.TbPpzCarAuditLog{
		AuditId:     auditId,
		Uid:         uid,
		CarId:       carId,
		AuditData:   auditData,
		AuditStatus: auditStatus,
	}

	return ppz.TbPpzCarAuditLogModel.Create(log)
}

// UpdateCarAuditStatus 更新车辆审核状态
func UpdateCarAuditStatus(auditId int64, auditStatus int) error {
	audit, err := ppz.TbPpzCarAuditModel.GetById(auditId)
	if err != nil {
		return err
	}

	audit.AuditStatus = auditStatus
	audit.UpdatedAt = time.Now()

	err = ppz.TbPpzCarAuditModel.Update(audit)
	if err != nil {
		return err
	}

	// 记录审核日志
	_, err = CreateCarAuditLog(auditId, audit.Uid, audit.CarId, audit.AuditData, auditStatus)
	if err != nil {
		return err
	}

	return nil
}

// GetCarAuditById 根据ID获取车辆审核记录
func GetCarAuditById(auditId int64) (*ppz.TbPpzCarAudit, error) {
	return ppz.TbPpzCarAuditModel.GetById(auditId)
}

// GetCarAuditByUidAndId 根据用户ID和审核ID获取车辆审核记录
func GetCarAuditByUidAndId(uid, auditId int64) (*ppz.TbPpzCarAudit, error) {
	return ppz.TbPpzCarAuditModel.GetByUidAndId(uid, auditId)
}

// ListCarAuditByUid 根据用户ID获取车辆审核列表
func ListCarAuditByUid(uid int64, auditStatus int) ([]*ppz.TbPpzCarAudit, error) {
	return ppz.TbPpzCarAuditModel.ListByUid(uid, auditStatus)
}

// DeleteCarAudit 删除车辆审核记录
func DeleteCarAudit(auditId int64) error {
	audit, err := ppz.TbPpzCarAuditModel.GetById(auditId)
	if err != nil {
		return err
	}

	err = ppz.TbPpzCarAuditModel.Delete(auditId)
	if err != nil {
		return err
	}

	// 记录审核日志
	_, err = CreateCarAuditLog(auditId, audit.Uid, audit.CarId, audit.AuditData, ppz.AuditStatusDeleted)
	if err != nil {
		return err
	}

	return nil
}

// UpdateCarAuditData 更新车辆审核数据
func UpdateCarAuditData(auditId int64, auditData map[string]interface{}) error {
	audit, err := ppz.TbPpzCarAuditModel.GetById(auditId)
	if err != nil {
		return err
	}

	// 将审核数据转换为JSON字符串
	dataJSON, err := json.Marshal(auditData)
	if err != nil {
		return err
	}

	audit.AuditData = string(dataJSON)
	audit.AuditStatus = ppz.AuditStatusPending
	audit.UpdatedAt = time.Now()

	err = ppz.TbPpzCarAuditModel.Update(audit)
	if err != nil {
		return err
	}

	// 记录审核日志
	_, err = CreateCarAuditLog(auditId, audit.Uid, audit.CarId, string(dataJSON), ppz.AuditStatusPending)
	if err != nil {
		return err
	}

	return nil
}

// GetCarAuditLogsByAuditId 根据审核ID获取审核日志列表
func GetCarAuditLogsByAuditId(auditId int64) ([]*ppz.TbPpzCarAuditLog, error) {
	return ppz.TbPpzCarAuditLogModel.ListByAuditId(auditId)
}

// GetCarAuditLogsByUid 根据用户ID获取审核日志列表
func GetCarAuditLogsByUid(uid int64) ([]*ppz.TbPpzCarAuditLog, error) {
	return ppz.TbPpzCarAuditLogModel.ListByUid(uid)
}

// GetCarAuditLogsByCarId 根据车辆ID获取审核日志列表
func GetCarAuditLogsByCarId(carId int64) ([]*ppz.TbPpzCarAuditLog, error) {
	return ppz.TbPpzCarAuditLogModel.ListByCarId(carId)
}
