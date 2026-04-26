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

// ActionCarAuditOverviewStats 获取车辆审核概览统计
// 路由: POST /ppz_admin/carAuditOverviewStats
// 返回待审核、已通过、已驳回的车辆数量
func (c *PpzAdminController) ActionCarAuditOverviewStats(ctx context.Context, req *ppzCs.CarAuditOverviewStatsRequest) (*ppzCs.CarAuditOverviewStatsResponse, error) {
	return ppzBiz.PpzAdminBusiness.CarAuditOverviewStats(ctx, req)
}

// ActionCarAuditList 获取车辆审核列表（按司机聚合）
// 路由: POST /ppz_admin/carAuditList
// 参数: page-页码, page_size-每页条数, audit_status-审核状态, uid-用户ID筛选, account-账号筛选, name-姓名筛选, phone-手机号筛选
// 返回按司机聚合的车辆审核列表
func (c *PpzAdminController) ActionCarAuditList(ctx context.Context, req *ppzCs.CarAuditListRequest) (*ppzCs.CarAuditListResponse, error) {
	return ppzBiz.PpzAdminBusiness.CarAuditList(ctx, req)
}

// ActionApproveCarAudit 审核通过车辆
// 路由: POST /ppz_admin/approveCarAudit
// 参数: audit_id-审核记录ID
func (c *PpzAdminController) ActionApproveCarAudit(ctx context.Context, req *ppzCs.ApproveCarAuditRequest) (*ppzCs.ApproveCarAuditResponse, error) {
	return ppzBiz.PpzAdminBusiness.ApproveCarAuditWithReason(ctx, req)
}

// ActionRejectCarAudit 审核驳回车辆
// 路由: POST /ppz_admin/rejectCarAudit
// 参数: audit_id-审核记录ID, reject_reason-驳回原因
func (c *PpzAdminController) ActionRejectCarAudit(ctx context.Context, req *ppzCs.RejectCarAuditRequest) (*ppzCs.RejectCarAuditResponse, error) {
	return ppzBiz.PpzAdminBusiness.RejectCarAuditWithReason(ctx, req)
}
