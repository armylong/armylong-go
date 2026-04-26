// Package ppz 提供拼拼车相关的请求/响应参数定义
package ppz

import (
	"time"

	ppzModel "github.com/armylong/armylong-go/internal/model/ppz"
)

// GetPpzUserInfoRequest 获取拼拼坐用户信息请求参数
type GetPpzUserInfoRequest struct{}

// GetPpzUserInfoResponse 获取拼拼坐用户信息响应
type GetPpzUserInfoResponse struct {
	CarCount     int `json:"car_count"`     // 车辆数量
	UserStatus   int `json:"user_status"`   // 用户状态: 1正常, 2已封禁
	DriverStatus int `json:"driver_status"` // 司机状态: 1正常, 2已封禁
}

// AddMyCarRequest 新增车辆请求参数
type AddMyCarRequest struct {
	CarModel     string `json:"car_model" form:"car_model"`         // 车辆型号（必填）
	LicensePhoto string `json:"license_photo" form:"license_photo"` // 行驶证照片（必填）
	DriverPhoto  string `json:"driver_photo" form:"driver_photo"`   // 驾驶证照片（必填）
	Seats        int    `json:"seats" form:"seats"`                 // 乘客座位数（必填）
	CarPhoto     string `json:"car_photo" form:"car_photo"`         // 车辆生活照（必填）
	Description  string `json:"description" form:"description"`     // 车辆简介（必填）
}

// AddMyCarResponse 新增车辆响应
type AddMyCarResponse struct {
	CarId int64 `json:"car_id"` // 新增车辆的ID
}

// GetMyCarsRequest 获取我的车辆列表请求参数
type GetMyCarsRequest struct {
	ReviewStatus int `json:"review_status" form:"review_status"` // 审核状态筛选：0-全部 1-审核中 2-审核通过 3-审核拒绝
}

// GetMyCarsResponse 获取我的车辆列表响应
type GetMyCarsResponse struct {
	List []map[string]interface{} `json:"list"` // 车辆审核列表
}

// DeleteMyCarRequest 删除车辆请求参数
type DeleteMyCarRequest struct {
	CarId int64 `json:"car_id" form:"car_id"` // 车辆ID（必填）
}

// DeleteMyCarResponse 删除车辆响应（空结构体，用于类型占位）
type DeleteMyCarResponse struct{}

// CheckDriverResponse 检查是否为认证司机响应
type CheckDriverResponse struct {
	IsCertified bool `json:"is_certified"` // 是否为认证司机（有审核通过的车辆）
}

// ========= 后台管理相关结构 =========

// OverviewStatsRequest 获取概览统计请求
type OverviewStatsRequest struct{}

// OverviewStatsResponse 获取概览统计响应
// 说明：司机总数 = 有车辆的用户数，车辆总数 = 审核通过的车辆数
type OverviewStatsResponse struct {
	TotalDrivers  int64 `json:"total_drivers"`  // 司机总数（有车辆的用户数）
	BannedDrivers int64 `json:"banned_drivers"` // 封禁司机数
	TotalCars     int64 `json:"total_cars"`     // 车辆总数（审核通过的车辆数）
}

// DriverListRequest 获取司机列表请求
type DriverListRequest struct {
	Page     int `json:"page" form:"page"`           // 页码，从1开始
	PageSize int `json:"page_size" form:"page_size"` // 每页条数
	Status   int `json:"status" form:"status"`       // 状态筛选：0-全部 1-正常 2-已封禁
}

// DriverInfo 司机信息（后台展示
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

// CarSimpleInfo 车辆简要信息
type CarSimpleInfo struct {
	Id           int64  `json:"id"`            // 车辆ID
	CarModel     string `json:"car_model"`     // 车辆型号
	ReviewStatus int    `json:"review_status"` // 审核状态
}

// DriverListResponse 获取司机列表响应
type DriverListResponse struct {
	Drivers  []*DriverInfo `json:"drivers"`   // 司机列表
	Total    int64         `json:"total"`     // 总记录数
	Page     int           `json:"page"`      // 当前页码
	PageSize int           `json:"page_size"` // 每页条数
}

// BanDriverRequest 封禁司机请求
type BanDriverRequest struct {
	Uid       int64  `json:"uid" form:"uid"`               // 用户ID（必填）
	BanReason string `json:"ban_reason" form:"ban_reason"` // 封禁原因（可选）
}

// BanDriverResponse 封禁司机响应（空结构体，用于类型占位）
type BanDriverResponse struct{}

// UnbanDriverRequest 解封司机请求
type UnbanDriverRequest struct {
	Uid int64 `json:"uid" form:"uid"` // 用户ID（必填）
}

// UnbanDriverResponse 解封司机响应（空结构体，用于类型占位）
type UnbanDriverResponse struct{}

// GetCarDetailRequest 获取车辆详情请求
type GetCarDetailRequest struct {
	CarId int64 `json:"car_id" form:"car_id"` // 车辆ID（必填）
}

// GetCarDetailResponse 获取车辆详情响应
type GetCarDetailResponse struct {
	Car *ppzModel.TbPpzCars `json:"car"` // 车辆详情
}
