// Package ppz 提供拼拼车相关的请求/响应参数定义
package ppz

import (
	"time"

	ppzModel "github.com/armylong/armylong-go/internal/model/ppz"
)

type GetPpzUserInfoRequest struct{}

type GetPpzUserInfoResponse struct {
	CarCount     int `json:"car_count"`     // 车辆数量
	Status       int `json:"status"`        // 用户状态: 1-正常 2-已封禁
	DriverStatus int `json:"driver_status"` // 司机状态: 1-正常 2-已封禁
}

type AddMyCarRequest struct {
	CarModel     string `json:"car_model" form:"car_model"`         // 车辆型号（必填）
	LicensePhoto string `json:"license_photo" form:"license_photo"` // 行驶证照片（必填）
	DriverPhoto  string `json:"driver_photo" form:"driver_photo"`   // 驾驶证照片（必填）
	Seats        int    `json:"seats" form:"seats"`                 // 乘客座位数（必填）
	CarPhoto     string `json:"car_photo" form:"car_photo"`         // 车辆生活照（必填）
	Description  string `json:"description" form:"description"`     // 车辆简介（必填）
}

type AddMyCarResponse struct {
	AuditId int64 `json:"audit_id"` // 审核记录ID
	CarId   int64 `json:"car_id"`   // 车辆ID（审核通过后才有值）
}

type EditMyCarRequest struct {
	AuditId      int64  `json:"audit_id" form:"audit_id"`           // 审核记录ID（必填）
	CarId        int64  `json:"car_id" form:"car_id"`               // 车辆ID（兼容旧版本）
	CarModel     string `json:"car_model" form:"car_model"`         // 车辆型号（必填）
	LicensePhoto string `json:"license_photo" form:"license_photo"` // 行驶证照片（必填）
	DriverPhoto  string `json:"driver_photo" form:"driver_photo"`   // 驾驶证照片（必填）
	Seats        int    `json:"seats" form:"seats"`                 // 乘客座位数（必填）
	CarPhoto     string `json:"car_photo" form:"car_photo"`         // 车辆生活照（必填）
	Description  string `json:"description" form:"description"`     // 车辆简介（必填）
}

type EditMyCarResponse struct {
	AuditId int64 `json:"audit_id"` // 审核记录ID
	CarId   int64 `json:"car_id"`   // 车辆ID
}

type GetMyCarsRequest struct {
	ReviewStatus int `json:"review_status" form:"review_status"` // 审核状态筛选：0-全部 1-待审核 2-已审核 3-已驳回（兼容旧版本）
	AuditStatus  int `json:"audit_status" form:"audit_status"`   // 审核状态筛选：0-全部 1-待审核 2-已审核 3-已驳回
}

type CarAuditInfo struct {
	AuditId      int64                  `json:"audit_id"`      // 审核记录ID
	CarId        int64                  `json:"car_id"`        // 车辆ID（审核通过后才有值）
	Uid          int64                  `json:"uid"`           // 用户ID
	CarModel     string                 `json:"car_model"`     // 车辆型号
	LicensePhoto string                 `json:"license_photo"` // 行驶证照片
	DriverPhoto  string                 `json:"driver_photo"`  // 驾驶证照片
	Seats        int                    `json:"seats"`         // 乘客座位数
	CarPhoto     string                 `json:"car_photo"`     // 车辆生活照
	Description  string                 `json:"description"`   // 车辆简介
	AuditStatus  int                    `json:"audit_status"`  // 审核状态: 0-删除 1-待审核 2-已审核 3-已驳回
	ReviewStatus int                    `json:"review_status"` // 兼容旧版本，等于audit_status
	AuditData    *ppzModel.CarAuditData `json:"audit_data"`    // 提交的车辆数据
	CreatedAt    time.Time              `json:"created_at"`    // 创建时间
	UpdatedAt    time.Time              `json:"updated_at"`    // 更新时间
}

type CarAuditDetail struct {
	AuditId      int64                  `json:"audit_id"`      // 审核记录ID
	CarId        int64                  `json:"car_id"`        // 车辆ID（审核通过后才有值）
	Uid          int64                  `json:"uid"`           // 用户ID
	CarModel     string                 `json:"car_model"`     // 车辆型号
	LicensePhoto string                 `json:"license_photo"` // 行驶证照片
	DriverPhoto  string                 `json:"driver_photo"`  // 驾驶证照片
	Seats        int                    `json:"seats"`         // 乘客座位数
	CarPhoto     string                 `json:"car_photo"`     // 车辆生活照
	Description  string                 `json:"description"`   // 车辆简介
	AuditStatus  int                    `json:"audit_status"`  // 审核状态: 0-删除 1-待审核 2-已审核 3-已驳回
	ReviewStatus int                    `json:"review_status"` // 兼容旧版本，等于audit_status
	AuditData    *ppzModel.CarAuditData `json:"audit_data"`    // 提交的车辆数据
	CreatedAt    time.Time              `json:"created_at"`    // 创建时间
	UpdatedAt    time.Time              `json:"updated_at"`    // 更新时间
}

type GetMyCarsResponse struct {
	List []*CarAuditInfo `json:"list"` // 车辆列表
}

type DeleteMyCarRequest struct {
	AuditId int64 `json:"audit_id" form:"audit_id"` // 审核记录ID（必填）
	CarId   int64 `json:"car_id" form:"car_id"`     // 车辆ID（兼容旧版本）
}

type DeleteMyCarResponse struct{}

type CheckDriverResponse struct {
	IsCertified bool `json:"is_certified"` // 是否为认证司机（有审核通过的车辆）
}

type OverviewStatsRequest struct{}

type OverviewStatsResponse struct {
	TotalDrivers  int64 `json:"total_drivers"`  // 司机总数（有车辆的用户数）
	BannedDrivers int64 `json:"banned_drivers"` // 封禁司机数
	TotalCars     int64 `json:"total_cars"`     // 车辆总数（审核通过的车辆数）
}

type DriverListRequest struct {
	Page     int `json:"page" form:"page"`           // 页码，从1开始
	PageSize int `json:"page_size" form:"page_size"` // 每页条数
	Status   int `json:"status" form:"status"`       // 状态筛选：0-全部 1-正常 2-已封禁
}

type DriverInfo struct {
	Uid              int64            `json:"uid"`                // 用户ID
	Account          string           `json:"account"`            // 账号
	Name             string           `json:"name"`               // 姓名
	Status           int              `json:"status"`             // 状态: 1-正常 2-已封禁
	BanReason        string           `json:"ban_reason"`         // 封禁原因
	BannedAt         time.Time        `json:"banned_at"`          // 封禁时间
	CarCount         int64            `json:"car_count"`          // 车辆数
	ApprovedCarCount int64            `json:"approved_car_count"` // 审核通过车辆数
	Cars             []*CarSimpleInfo `json:"cars"`               // 车辆列表
}

type CarSimpleInfo struct {
	CarId        int64  `json:"car_id"`        // 车辆ID
	CarModel     string `json:"car_model"`     // 车辆型号
	AuditStatus  int    `json:"audit_status"`  // 审核状态
	ReviewStatus int    `json:"review_status"` // 兼容旧版本
}

type DriverListResponse struct {
	Drivers  []*DriverInfo `json:"drivers"`   // 司机列表
	Total    int64         `json:"total"`     // 总记录数
	Page     int           `json:"page"`      // 当前页码
	PageSize int           `json:"page_size"` // 每页条数
}

type BanDriverRequest struct {
	Uid       int64  `json:"uid" form:"uid"`               // 用户ID（必填）
	BanReason string `json:"ban_reason" form:"ban_reason"` // 封禁原因（可选）
}

type BanDriverResponse struct{}

type UnbanDriverRequest struct {
	Uid int64 `json:"uid" form:"uid"` // 用户ID（必填）
}

type UnbanDriverResponse struct{}

type GetCarDetailRequest struct {
	AuditId int64 `json:"audit_id" form:"audit_id"` // 审核记录ID
	CarId   int64 `json:"car_id" form:"car_id"`     // 车辆ID（兼容旧版本）
}

type GetCarDetailResponse struct {
	Car *CarAuditDetail `json:"car"` // 车辆详情
}
