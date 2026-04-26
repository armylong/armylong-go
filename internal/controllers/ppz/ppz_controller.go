// Package ppz 提供拼拼坐相关的Controller
// 路由路径: /ppz/*
// 需要登录认证
package ppz

import (
	"context"

	ppzBiz "github.com/armylong/armylong-go/internal/business/ppz"
	"github.com/armylong/armylong-go/internal/common/auth"
	ppzCs "github.com/armylong/armylong-go/internal/cs/ppz"
)

// PpzController 拼拼坐控制器
type PpzController struct{}

// ActionGetPpzUserInfo 获取拼拼坐用户信息
// 路由: POST /ppz/getPpzUserInfo
// 说明: 需要登录认证
func (c *PpzController) ActionGetPpzUserInfo(ctx context.Context, req *ppzCs.GetPpzUserInfoRequest) (*ppzCs.GetPpzUserInfoResponse, error) {
	uid := auth.LoginUid(ctx)
	return ppzBiz.PpzBusiness.GetPpzUserInfo(ctx, uid)
}

// ActionAddMyCar 新增车辆
// 路由: POST /ppz/addMyCar
// 说明: 需要登录认证，提交后默认审核状态为"审核中"
// 注意: 封禁状态的司机无法添加车辆
func (c *PpzController) ActionAddMyCar(ctx context.Context, req *ppzCs.AddMyCarRequest) (*ppzCs.AddMyCarResponse, error) {
	uid := auth.LoginUid(ctx)
	return ppzBiz.PpzBusiness.AddMyCar(ctx, uid, req)
}

// ActionGetMyCars 获取我的车辆列表
// 路由: POST /ppz/getMyCars
// 说明: 需要登录认证，支持按审核状态筛选
func (c *PpzController) ActionGetMyCars(ctx context.Context, req *ppzCs.GetMyCarsRequest) (*ppzCs.GetMyCarsResponse, error) {
	uid := auth.LoginUid(ctx)
	return ppzBiz.PpzBusiness.GetMyCars(ctx, uid, req)
}

// ActionDeleteMyCar 删除车辆
// 路由: POST /ppz/deleteMyCar
// 说明: 需要登录认证，只能删除自己的车辆
func (c *PpzController) ActionDeleteMyCar(ctx context.Context, req *ppzCs.DeleteMyCarRequest) (*ppzCs.DeleteMyCarResponse, error) {
	uid := auth.LoginUid(ctx)
	return ppzBiz.PpzBusiness.DeleteMyCar(ctx, uid, req)
}

// ActionCheckDriver 检查是否为认证司机
// 路由: POST /ppz/checkDriver
// 说明: 需要登录认证，检查是否有审核通过的车辆
// 注意: 封禁状态的司机即使有已审核的车辆也会返回未认证
func (c *PpzController) ActionCheckDriver(ctx context.Context, req *struct{}) (*ppzCs.CheckDriverResponse, error) {
	uid := auth.LoginUid(ctx)
	return ppzBiz.PpzBusiness.CheckDriver(ctx, uid)
}
