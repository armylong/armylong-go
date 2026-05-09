// Package ppz 提供拼拼车相关的请求/响应参数定义
package ppz

import (
	"encoding/json"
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
	CarModel           string `json:"car_model" form:"car_model"`                       // 车辆型号（必填）
	CarLicensePhoto    string `json:"car_license_photo" form:"car_license_photo"`       // 行驶证照片（必填）
	DriverLicensePhoto string `json:"driver_license_photo" form:"driver_license_photo"` // 驾驶证照片（必填）
	LicensePlate       string `json:"license_plate" form:"license_plate"`               // 车牌号（必填）
	CarColor           string `json:"car_color" form:"car_color"`                       // 车辆颜色（必填）
	Seats              int    `json:"seats" form:"seats"`                               // 乘客座位数（必填）
	CarPhoto           string `json:"car_photo" form:"car_photo"`                       // 车辆照片（必填）
	Description        string `json:"description" form:"description"`                   // 车辆简介（必填）
}

type AddMyCarResponse struct {
	AuditId int64 `json:"audit_id"` // 审核记录ID
	CarId   int64 `json:"car_id"`   // 车辆ID（审核通过后才有值）
}

type EditMyCarRequest struct {
	AuditId            int64  `json:"audit_id" form:"audit_id"`                         // 审核记录ID（必填）
	CarId              int64  `json:"car_id" form:"car_id"`                             // 车辆ID（兼容旧版本）
	CarModel           string `json:"car_model" form:"car_model"`                       // 车辆型号（必填）
	CarLicensePhoto    string `json:"car_license_photo" form:"car_license_photo"`       // 行驶证照片（必填）
	DriverLicensePhoto string `json:"driver_license_photo" form:"driver_license_photo"` // 驾驶证照片（必填）
	LicensePlate       string `json:"license_plate" form:"license_plate"`               // 车牌号（必填）
	CarColor           string `json:"car_color" form:"car_color"`                       // 车辆颜色（必填）
	Seats              int    `json:"seats" form:"seats"`                               // 乘客座位数（必填）
	CarPhoto           string `json:"car_photo" form:"car_photo"`                       // 车辆照片（必填）
	Description        string `json:"description" form:"description"`                   // 车辆简介（必填）
}

type EditMyCarResponse struct {
	AuditId int64 `json:"audit_id"` // 审核记录ID
	CarId   int64 `json:"car_id"`   // 车辆ID
}

type GetMyCarsRequest struct {
	ReviewStatus int `json:"review_status" form:"review_status"` // 审核状态筛选：0-全部 1-待审核 2-已审核 3-已驳回（兼容旧版本）
	AuditStatus  int `json:"audit_status" form:"audit_status"`   // 审核状态筛选：0-全部 1-待审核 2-已审核 3-已驳回
}

type CarAuditDetail struct {
	AuditId            int64                  `json:"audit_id"`            // 审核记录ID
	CarId              int64                  `json:"car_id"`              // 车辆ID（审核通过后才有值）
	Uid                int64                  `json:"uid"`                 // 用户ID
	CarModel           string                 `json:"car_model"`           // 车辆型号
	CarLicensePhoto    string                 `json:"car_license_photo"`   // 行驶证照片
	DriverLicensePhoto string                 `json:"driver_license_photo"` // 驾驶证照片
	LicensePlate       string                 `json:"license_plate"`       // 车牌号
	CarColor           string                 `json:"car_color"`           // 车辆颜色
	Seats              int                    `json:"seats"`               // 乘客座位数
	CarPhoto           string                 `json:"car_photo"`           // 车辆照片
	Description        string                 `json:"description"`         // 车辆简介
	AuditStatus        int                    `json:"audit_status"`        // 审核状态: 0-删除 1-待审核 2-已审核 3-已驳回
	ReviewStatus       int                    `json:"review_status"`       // 兼容旧版本，等于audit_status
	AuditReason        string                 `json:"audit_reason"`        // 审核理由
	AuditData          *ppzModel.CarAuditData `json:"audit_data"`          // 提交的车辆数据
	CreatedAt          time.Time              `json:"created_at"`          // 创建时间
	UpdatedAt          time.Time              `json:"updated_at"`          // 更新时间
}

type GetMyCarsResponse struct {
	List []*ppzModel.TbPpzCarAudit `json:"list"` // 车辆列表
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

type CarAuditOverviewStatsRequest struct{}

type CarAuditOverviewStatsResponse struct {
	PendingCount  int64 `json:"pending_count"`  // 待审核数量
	ApprovedCount int64 `json:"approved_count"` // 已通过数量
	RejectedCount int64 `json:"rejected_count"` // 已驳回数量
}

type CarAuditListRequest struct {
	Page        int    `json:"page" form:"page"`                 // 页码，从1开始
	PageSize    int    `json:"page_size" form:"page_size"`       // 每页条数
	AuditStatus int    `json:"audit_status" form:"audit_status"` // 审核状态: 0-全部 1-待审核 2-已通过 3-已驳回
	Uid         int64  `json:"uid" form:"uid"`                   // 用户ID筛选（可选）
	Account     string `json:"account" form:"account"`           // 账号筛选（可选）
	Name        string `json:"name" form:"name"`                 // 姓名筛选（可选）
	Phone       string `json:"phone" form:"phone"`               // 手机号筛选（可选）
}

type CarAuditDriverItem struct {
	Uid              int64           `json:"uid"`                // 用户ID
	Account          string          `json:"account"`            // 账号
	Name             string          `json:"name"`               // 姓名
	Phone            string          `json:"phone"`              // 手机号
	PendingCarCount  int             `json:"pending_car_count"`  // 待审核车辆数
	ApprovedCarCount int             `json:"approved_car_count"` // 已通过车辆数
	RejectedCarCount int             `json:"rejected_car_count"` // 已驳回车辆数
	Cars             []*CarAuditItem `json:"cars"`               // 车辆列表
}

type CarAuditItem struct {
	AuditId     int64     `json:"audit_id"`     // 审核记录ID
	CarId       int64     `json:"car_id"`       // 车辆ID
	CarModel    string    `json:"car_model"`    // 车辆型号
	Seats       int       `json:"seats"`        // 座位数
	AuditStatus int       `json:"audit_status"` // 审核状态
	CreatedAt   time.Time `json:"created_at"`   // 创建时间
	UpdatedAt   time.Time `json:"updated_at"`   // 更新时间
}

type CarAuditListResponse struct {
	Drivers  []*CarAuditDriverItem `json:"drivers"`   // 司机列表（按司机聚合）
	Total    int64                 `json:"total"`     // 总记录数
	Page     int                   `json:"page"`      // 当前页码
	PageSize int                   `json:"page_size"` // 每页条数
}

type ApproveCarAuditRequest struct {
	AuditId     int64  `json:"audit_id" form:"audit_id"`         // 审核记录ID（必填）
	AuditReason string `json:"audit_reason" form:"audit_reason"` // 审核理由（可选）
}

type ApproveCarAuditResponse struct{}

type RejectCarAuditRequest struct {
	AuditId     int64  `json:"audit_id" form:"audit_id"`         // 审核记录ID（必填）
	AuditReason string `json:"audit_reason" form:"audit_reason"` // 审核理由（可选）
}

type RejectCarAuditResponse struct{}

type AddressPickerDataRequest struct{}

type RecentAddressItem struct {
	Remark       string          `json:"remark"`
	GaodeData    json.RawMessage `json:"gaode_data"`
	FromOrder    string          `json:"from_order"`
}

type AddressPickerDataResponse struct {
	RecentStart []*RecentAddressItem `json:"recent_start"`
	RecentDest  []*RecentAddressItem `json:"recent_dest"`
	SavedList   []*AddressListItem  `json:"saved_list"`
}
