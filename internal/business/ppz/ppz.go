// Package ppz 提供拼拼坐相关的通用业务逻辑
// 包括车辆管理、司机认证等核心功能
package ppz

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	ppzCs "github.com/armylong/armylong-go/internal/cs/ppz"
	ppzModel "github.com/armylong/armylong-go/internal/model/ppz"
)

// ppzBusiness 拼拼坐通用业务结构
type ppzBusiness struct{}

// PpzBusiness 拼拼坐通用业务单例
var PpzBusiness = &ppzBusiness{}

// GetPpzUserInfo 获取拼拼坐用户信息
// 参数:
//   - uid: 用户ID
//
// 返回:
//   - 拼拼坐用户信息响应，失败时返回 error
func (b *ppzBusiness) GetPpzUserInfo(ctx context.Context, uid int64) (*ppzCs.GetPpzUserInfoResponse, error) {
	if uid == 0 {
		return nil, errors.New("请先登录")
	}

	user, err := ppzModel.TbPpzUserModel.GetOrCreateByUid(uid)
	if err != nil {
		return nil, fmt.Errorf("获取用户信息失败: %w", err)
	}

	return &ppzCs.GetPpzUserInfoResponse{
		CarCount:     user.CarCount,
		UserStatus:   user.Status,
		DriverStatus: user.DriverStatus,
	}, nil
}

// AddMyCar 新增车辆
// 参数:
//   - uid: 用户ID
//   - req: 新增车辆请求参数
//
// 返回:
//   - 新增车辆响应（包含审核ID），失败时返回 error
func (b *ppzBusiness) AddMyCar(ctx context.Context, uid int64, req *ppzCs.AddMyCarRequest) (*ppzCs.AddMyCarResponse, error) {
	if uid == 0 {
		return nil, errors.New("请先登录")
	}

	isDriverBanned, err := ppzModel.TbPpzUserModel.IsDriverBanned(uid)
	if err != nil {
		return nil, fmt.Errorf("检查用户状态失败: %w", err)
	}
	if isDriverBanned {
		return nil, errors.New("您已被封禁，无法添加车辆")
	}

	if req.CarModel == "" {
		return nil, errors.New("车辆型号不能为空")
	}
	if req.LicensePhoto == "" {
		return nil, errors.New("行驶证照片不能为空")
	}
	if req.DriverPhoto == "" {
		return nil, errors.New("驾驶证照片不能为空")
	}
	if req.Seats <= 0 {
		return nil, errors.New("乘客座位数必须大于0")
	}
	if req.CarPhoto == "" {
		return nil, errors.New("车辆生活照不能为空")
	}
	if req.Description == "" {
		return nil, errors.New("车辆简介不能为空")
	}

	// 在审核表中添加一条记录
	auditData := map[string]interface{}{
		"car_model":     req.CarModel,
		"license_photo": req.LicensePhoto,
		"driver_photo":  req.DriverPhoto,
		"seats":         req.Seats,
		"car_photo":     req.CarPhoto,
		"description":   req.Description,
	}

	auditId, err := CreateCarAudit(uid, 0, auditData)
	if err != nil {
		return nil, fmt.Errorf("创建审核记录失败: %w", err)
	}

	_, _ = ppzModel.TbPpzUserModel.GetOrCreateByUid(uid)

	return &ppzCs.AddMyCarResponse{
		CarId: auditId, // 返回审核ID
	}, nil
}

// CarAuditResponse 车辆审核响应结构
type CarAuditResponse struct {
	AuditId     int64                  `json:"audit_id"`     // 审核ID
	CarId       int64                  `json:"car_id"`       // 车辆ID
	AuditData   map[string]interface{} `json:"audit_data"`   // 解析后的审核数据
	AuditStatus int                    `json:"audit_status"` // 审核状态
	CreatedAt   time.Time              `json:"created_at"`   // 创建时间
	UpdatedAt   time.Time              `json:"updated_at"`   // 更新时间
}

// GetMyCars 获取我的车辆列表
// 参数:
//   - uid: 用户ID
//   - req: 获取车辆列表请求参数
//
// 返回:
//   - 车辆列表响应，失败时返回 error
func (b *ppzBusiness) GetMyCars(ctx context.Context, uid int64, req *ppzCs.GetMyCarsRequest) (*ppzCs.GetMyCarsResponse, error) {
	if uid == 0 {
		return nil, errors.New("请先登录")
	}

	isDriverBanned, err := ppzModel.TbPpzUserModel.IsDriverBanned(uid)
	if err != nil {
		return nil, fmt.Errorf("检查用户状态失败: %w", err)
	}
	if isDriverBanned {
		return nil, errors.New("您的司机状态异常，不能管理车辆，如有需要请联系客服")
	}

	if req.ReviewStatus < 0 || req.ReviewStatus > 3 {
		req.ReviewStatus = 0
	}

	// 从审核表查询数据
	audits, err := ListCarAuditByUid(uid, req.ReviewStatus)
	if err != nil {
		return nil, fmt.Errorf("获取车辆列表失败: %w", err)
	}

	// 转换为响应格式，解析 audit_data
	responseList := make([]map[string]interface{}, 0, len(audits))
	for _, audit := range audits {
		// 解析 audit_data
		var auditData map[string]interface{}
		if audit.AuditData != "" {
			_ = json.Unmarshal([]byte(audit.AuditData), &auditData)
		}

		// 构建响应数据
		carData := map[string]interface{}{
			"audit_id":     audit.AuditId,
			"car_id":       audit.CarId,
			"audit_data":   auditData,
			"audit_status": audit.AuditStatus,
			"created_at":   audit.CreatedAt,
			"updated_at":   audit.UpdatedAt,
		}

		// 将解析后的数据合并到 carData 中
		if auditData != nil {
			for k, v := range auditData {
				carData[k] = v
			}
		}

		responseList = append(responseList, carData)
	}

	return &ppzCs.GetMyCarsResponse{
		List: responseList,
	}, nil
}

// DeleteMyCar 删除车辆
// 参数:
//   - uid: 用户ID
//   - req: 删除车辆请求参数
//
// 返回:
//   - 成功时返回 nil, nil，失败时返回 nil, error
func (b *ppzBusiness) DeleteMyCar(ctx context.Context, uid int64, req *ppzCs.DeleteMyCarRequest) (*ppzCs.DeleteMyCarResponse, error) {
	if uid == 0 {
		return nil, errors.New("请先登录")
	}

	isDriverBanned, err := ppzModel.TbPpzUserModel.IsDriverBanned(uid)
	if err != nil {
		return nil, fmt.Errorf("检查用户状态失败: %w", err)
	}
	if isDriverBanned {
		return nil, errors.New("您的司机状态异常，不能管理车辆，如有需要请联系客服")
	}

	if req.CarId <= 0 {
		return nil, errors.New("车辆ID不能为空")
	}

	// 注意：这里需要根据实际情况从审核表中删除记录
	// 暂时保留原逻辑，后续需要修改为操作审核表
	car, err := ppzModel.TbPpzCarsModel.GetByUidAndId(uid, req.CarId)
	if err != nil || car == nil {
		return nil, errors.New("车辆不存在或无权限删除")
	}

	err = ppzModel.TbPpzCarsModel.Delete(req.CarId)
	if err != nil {
		return nil, fmt.Errorf("删除失败: %w", err)
	}

	return nil, nil
}

// CheckDriver 检查是否为认证司机
// 参数:
//   - uid: 用户ID
//
// 返回:
//   - 检查结果响应（包含是否为认证司机），失败时返回 error
func (b *ppzBusiness) CheckDriver(ctx context.Context, uid int64) (*ppzCs.CheckDriverResponse, error) {
	if uid == 0 {
		return nil, errors.New("请先登录")
	}

	isCertified, err := ppzModel.TbPpzCarsModel.HasApprovedCar(uid)
	if err != nil {
		return nil, fmt.Errorf("检查失败: %w", err)
	}

	isDriverBanned, _ := ppzModel.TbPpzUserModel.IsDriverBanned(uid)
	if isDriverBanned {
		isCertified = false
	}

	return &ppzCs.CheckDriverResponse{
		IsCertified: isCertified,
	}, nil
}
