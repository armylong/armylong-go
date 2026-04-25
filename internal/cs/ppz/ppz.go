// Package ppz 提供拼拼车相关的请求/响应参数定义
package ppz

import (
	ppzModel "github.com/armylong/armylong-go/internal/model/ppz"
)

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
	Success bool   `json:"success"` // 是否成功
	Message string `json:"message"` // 消息提示
	CarId   int64  `json:"car_id"`  // 新增车辆的ID
}

// GetMyCarsRequest 获取我的车辆列表请求参数
type GetMyCarsRequest struct {
	ReviewStatus int `json:"review_status" form:"review_status"` // 审核状态筛选：0-全部 1-审核中 2-审核通过 3-审核拒绝
}

// GetMyCarsResponse 获取我的车辆列表响应
type GetMyCarsResponse struct {
	Success bool               `json:"success"` // 是否成功
	Message string             `json:"message"` // 消息提示
	List    []*ppzModel.TbPpzCars `json:"list"`    // 车辆列表
}

// DeleteMyCarRequest 删除车辆请求参数
type DeleteMyCarRequest struct {
	CarId int64 `json:"car_id" form:"car_id"` // 车辆ID（必填）
}

// DeleteMyCarResponse 删除车辆响应
type DeleteMyCarResponse struct {
	Success bool   `json:"success"` // 是否成功
	Message string `json:"message"` // 消息提示
}

// CheckDriverResponse 检查是否为认证司机响应
type CheckDriverResponse struct {
	Success     bool   `json:"success"`      // 是否成功
	Message     string `json:"message"`      // 消息提示
	IsCertified bool   `json:"is_certified"` // 是否为认证司机（有审核通过的车辆）
}
