// Package ppz 提供拼拼车相关的Controller
// 路由路径: /ppz/*
// 需要登录认证
package ppz

import (
	"context"
	"errors"

	"github.com/armylong/armylong-go/internal/common/auth"
	ppzCs "github.com/armylong/armylong-go/internal/cs/ppz"
	ppzModel "github.com/armylong/armylong-go/internal/model/ppz"
)

// PpzController 拼拼车控制器
type PpzController struct{}

// ActionAddMyCar 新增车辆
// 路由: POST /ppz/addMyCar
// 说明: 需要登录认证，提交后默认审核状态为"审核中"
func (c *PpzController) ActionAddMyCar(ctx context.Context, req *ppzCs.AddMyCarRequest) (*ppzCs.AddMyCarResponse, error) {
	uid := auth.LoginUid(ctx)
	if uid == 0 {
		return &ppzCs.AddMyCarResponse{
			Success: false,
			Message: "请先登录",
		}, nil
	}

	if req.CarModel == "" {
		return &ppzCs.AddMyCarResponse{
			Success: false,
			Message: "车辆型号不能为空",
		}, nil
	}
	if req.LicensePhoto == "" {
		return &ppzCs.AddMyCarResponse{
			Success: false,
			Message: "行驶证照片不能为空",
		}, nil
	}
	if req.DriverPhoto == "" {
		return &ppzCs.AddMyCarResponse{
			Success: false,
			Message: "驾驶证照片不能为空",
		}, nil
	}
	if req.Seats <= 0 {
		return &ppzCs.AddMyCarResponse{
			Success: false,
			Message: "乘客座位数必须大于0",
		}, nil
	}
	if req.CarPhoto == "" {
		return &ppzCs.AddMyCarResponse{
			Success: false,
			Message: "车辆生活照不能为空",
		}, nil
	}
	if req.Description == "" {
		return &ppzCs.AddMyCarResponse{
			Success: false,
			Message: "车辆简介不能为空",
		}, nil
	}

	car := &ppzModel.TbPpzCars{
		Uid:          uid,
		CarModel:     req.CarModel,
		LicensePhoto: req.LicensePhoto,
		DriverPhoto:  req.DriverPhoto,
		Seats:        req.Seats,
		CarPhoto:     req.CarPhoto,
		Description:  req.Description,
	}

	carId, err := ppzModel.TbPpzCarsModel.Create(car)
	if err != nil {
		return &ppzCs.AddMyCarResponse{
			Success: false,
			Message: "添加车辆失败: " + err.Error(),
		}, nil
	}

	return &ppzCs.AddMyCarResponse{
		Success: true,
		Message: "车辆提交成功，等待审核",
		CarId:   carId,
	}, nil
}

// ActionGetMyCars 获取我的车辆列表
// 路由: POST /ppz/getMyCars
// 说明: 需要登录认证，支持按审核状态筛选
func (c *PpzController) ActionGetMyCars(ctx context.Context, req *ppzCs.GetMyCarsRequest) (*ppzCs.GetMyCarsResponse, error) {
	uid := auth.LoginUid(ctx)
	if uid == 0 {
		return &ppzCs.GetMyCarsResponse{
			Success: false,
			Message: "请先登录",
		}, nil
	}

	if req.ReviewStatus < 0 || req.ReviewStatus > 3 {
		req.ReviewStatus = 0
	}

	cars, err := ppzModel.TbPpzCarsModel.ListByUid(uid, req.ReviewStatus)
	if err != nil {
		return &ppzCs.GetMyCarsResponse{
			Success: false,
			Message: "获取车辆列表失败: " + err.Error(),
		}, nil
	}

	return &ppzCs.GetMyCarsResponse{
		Success: true,
		Message: "获取成功",
		List:    cars,
	}, nil
}

// ActionDeleteMyCar 删除车辆
// 路由: POST /ppz/deleteMyCar
// 说明: 需要登录认证，只能删除自己的车辆
func (c *PpzController) ActionDeleteMyCar(ctx context.Context, req *ppzCs.DeleteMyCarRequest) (*ppzCs.DeleteMyCarResponse, error) {
	uid := auth.LoginUid(ctx)
	if uid == 0 {
		return &ppzCs.DeleteMyCarResponse{
			Success: false,
			Message: "请先登录",
		}, nil
	}

	if req.CarId <= 0 {
		return &ppzCs.DeleteMyCarResponse{
			Success: false,
			Message: "车辆ID不能为空",
		}, nil
	}

	car, err := ppzModel.TbPpzCarsModel.GetByUidAndId(uid, req.CarId)
	if err != nil || car == nil {
		return &ppzCs.DeleteMyCarResponse{
			Success: false,
			Message: "车辆不存在或无权限删除",
		}, nil
	}

	err = ppzModel.TbPpzCarsModel.Delete(req.CarId)
	if err != nil {
		return &ppzCs.DeleteMyCarResponse{
			Success: false,
			Message: "删除失败: " + err.Error(),
		}, nil
	}

	return &ppzCs.DeleteMyCarResponse{
		Success: true,
		Message: "删除成功",
	}, nil
}

// ActionCheckDriver 检查是否为认证司机
// 路由: POST /ppz/checkDriver
// 说明: 需要登录认证，检查是否有审核通过的车辆
func (c *PpzController) ActionCheckDriver(ctx context.Context, req *struct{}) (*ppzCs.CheckDriverResponse, error) {
	uid := auth.LoginUid(ctx)
	if uid == 0 {
		return nil, errors.New("请先登录")
	}

	isCertified, err := ppzModel.TbPpzCarsModel.HasApprovedCar(uid)
	if err != nil {
		return &ppzCs.CheckDriverResponse{
			Success:     false,
			Message:   "检查失败: " + err.Error(),
			IsCertified: false,
		}, nil
	}

	return &ppzCs.CheckDriverResponse{
		Success:     true,
		Message:   "检查成功",
		IsCertified: isCertified,
	}, nil
}
