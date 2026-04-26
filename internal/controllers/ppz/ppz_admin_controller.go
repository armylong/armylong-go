// Package ppz 提供拼拼坐后台管理相关的Controller
// 路由路径: /ppz_admin/*
// 需要登录认证
package ppz

import (
	"context"

	ppzBiz "github.com/armylong/armylong-go/internal/business/ppz"
	ppzCs "github.com/armylong/armylong-go/internal/cs/ppz"
)

// PpzAdminController 拼拼坐后台管理控制器
type PpzAdminController struct{}

// ActionOverviewStats 获取拼拼坐概览统计数据
// 路由: POST /ppz_admin/overviewStats
// 返回司机总数、封禁司机数、车辆总数、审核通过车辆数
func (c *PpzAdminController) ActionOverviewStats(ctx context.Context, req *ppzCs.OverviewStatsRequest) (*ppzCs.OverviewStatsResponse, error) {
	return ppzBiz.PpzAdminBusiness.OverviewStats(ctx, req)
}

// ActionDriverList 获取司机列表（分页）
// 路由: POST /ppz_admin/driverList
// 参数: page-页码, page_size-每页条数, status-状态筛选(0-全部 1-正常 2-已封禁)
// 返回司机列表，包含司机基本信息和车辆信息
func (c *PpzAdminController) ActionDriverList(ctx context.Context, req *ppzCs.DriverListRequest) (*ppzCs.DriverListResponse, error) {
	return ppzBiz.PpzAdminBusiness.DriverList(ctx, req)
}

// ActionBanDriver 封禁司机
// 路由: POST /ppz_admin/banDriver
// 参数: uid-用户ID, ban_reason-封禁原因(可选)
// 说明: 封禁后该司机的所有车辆会被置为驳回状态，且无法添加新车辆
func (c *PpzAdminController) ActionBanDriver(ctx context.Context, req *ppzCs.BanDriverRequest) (*ppzCs.BanDriverResponse, error) {
	return ppzBiz.PpzAdminBusiness.BanDriver(ctx, req)
}

// ActionUnbanDriver 解封司机
// 路由: POST /ppz_admin/unbanDriver
// 参数: uid-用户ID
// 说明: 解封后司机可以添加新车辆，但需要重新审核
func (c *PpzAdminController) ActionUnbanDriver(ctx context.Context, req *ppzCs.UnbanDriverRequest) (*ppzCs.UnbanDriverResponse, error) {
	return ppzBiz.PpzAdminBusiness.UnbanDriver(ctx, req)
}

// ActionGetCarDetail 获取车辆详情
// 路由: POST /ppz_admin/getCarDetail
// 参数: car_id-车辆ID
// 返回车辆详细信息，包括所有图片
func (c *PpzAdminController) ActionGetCarDetail(ctx context.Context, req *ppzCs.GetCarDetailRequest) (*ppzCs.GetCarDetailResponse, error) {
	return ppzBiz.PpzAdminBusiness.GetCarDetail(ctx, req)
}
