// Package ppz 提供拼拼坐后台管理相关的业务逻辑
// 包括司机概览统计、司机列表、封禁/解封司机、车辆详情等功能
package ppz

import (
	"context"
	"fmt"
	"sort"
	"time"

	ppzCs "github.com/armylong/armylong-go/internal/cs/ppz"
	ppzModel "github.com/armylong/armylong-go/internal/model/ppz"
	"github.com/armylong/armylong-go/internal/model/user"
)

// ppzAdminBusiness 拼拼坐后台管理业务结构
type ppzAdminBusiness struct{}

// PpzAdminBusiness 拼拼坐后台管理业务单例
var PpzAdminBusiness = &ppzAdminBusiness{}

// OverviewStats 获取拼拼坐概览统计数据
// 说明：
//   - 司机总数 = 有车辆的用户数（去重）
//   - 封禁司机数 = 有车辆且状态为封禁的用户数
//   - 车辆总数 = 审核通过的车辆数
func (b *ppzAdminBusiness) OverviewStats(ctx context.Context, req *ppzCs.OverviewStatsRequest) (*ppzCs.OverviewStatsResponse, error) {
	totalDrivers, err := ppzModel.TbPpzCarsModel.CountDistinctUids()
	if err != nil {
		totalDrivers = 0
	}

	allUids, err := ppzModel.TbPpzCarsModel.GetAllDistinctUids()
	if err != nil {
		allUids = []int64{}
	}
	bannedDrivers := int64(0)
	for _, uid := range allUids {
		isDriverBanned, _ := ppzModel.TbPpzUserModel.IsDriverBanned(uid)
		if isDriverBanned {
			bannedDrivers++
		}
	}

	totalCars, err := ppzModel.TbPpzCarsModel.CountApprovedCars()
	if err != nil {
		totalCars = 0
	}

	return &ppzCs.OverviewStatsResponse{
		TotalDrivers:  totalDrivers,
		BannedDrivers: bannedDrivers,
		TotalCars:     totalCars,
	}, nil
}

// DriverList 获取司机列表（分页）
// 说明：
//   - 司机定义：所有有车辆的用户（从车辆表去重获取）
//   - 状态筛选：0-全部 1-正常（无司机记录或status=1） 2-已封禁（status=2）
func (b *ppzAdminBusiness) DriverList(ctx context.Context, req *ppzCs.DriverListRequest) (*ppzCs.DriverListResponse, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	offset := (req.Page - 1) * req.PageSize

	filteredUids, err := ppzModel.TbPpzCarsModel.GetDistinctUidsByStatus(req.Status)
	if err != nil {
		return nil, fmt.Errorf("获取司机列表失败: %w", err)
	}

	total := int64(len(filteredUids))

	sort.Slice(filteredUids, func(i, j int) bool {
		return filteredUids[i] > filteredUids[j]
	})

	endIdx := int(offset) + req.PageSize
	if endIdx > len(filteredUids) {
		endIdx = len(filteredUids)
	}
	pageUids := filteredUids
	if int(offset) < len(filteredUids) {
		pageUids = filteredUids[int(offset):endIdx]
	} else {
		pageUids = []int64{}
	}

	driverList := make([]*ppzCs.DriverInfo, 0, len(pageUids))

	for _, uid := range pageUids {
		driverRecord, _ := ppzModel.TbPpzUserModel.GetByUid(uid)

		driverStatus := ppzModel.DriverStatusNormal
		banReason := ""
		var bannedAt time.Time

		if driverRecord != nil {
			driverStatus = driverRecord.DriverStatus
			banReason = driverRecord.BanReason
			bannedAt = driverRecord.BannedAt
		}

		userInfo, err := user.TbUserModel.GetByUid(uid)
		if err != nil || userInfo == nil {
			userInfo = &user.TbUser{
				Uid:     uid,
				Account: "未知",
				Name:    "未知",
			}
		}

		carCount, _ := ppzModel.TbPpzCarsModel.CountByUid(uid)

		allCars, _ := ppzModel.TbPpzCarsModel.ListAllByUid(uid)
		approvedCarCount := int64(0)
		carSimpleList := make([]*ppzCs.CarSimpleInfo, 0, len(allCars))

		for _, car := range allCars {
			carSimpleList = append(carSimpleList, &ppzCs.CarSimpleInfo{
				Id:           car.Id,
				CarModel:     car.CarModel,
				ReviewStatus: car.ReviewStatus,
			})
			if car.ReviewStatus == ppzModel.ReviewStatusApproved {
				approvedCarCount++
			}
		}

		driverList = append(driverList, &ppzCs.DriverInfo{
			Uid:              uid,
			Account:          userInfo.Account,
			Name:             userInfo.Name,
			Status:           driverStatus,
			BanReason:        banReason,
			BannedAt:         bannedAt,
			CarCount:         carCount,
			ApprovedCarCount: approvedCarCount,
			Cars:             carSimpleList,
		})
	}

	return &ppzCs.DriverListResponse{
		Drivers:  driverList,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

// BanDriver 封禁司机
// 说明：
//   - 将司机状态置为已封禁
//   - 将该司机的所有车辆置为驳回状态
//   - 封禁后司机无法添加新车辆
func (b *ppzAdminBusiness) BanDriver(ctx context.Context, req *ppzCs.BanDriverRequest) (*ppzCs.BanDriverResponse, error) {
	if req.Uid == 0 {
		return nil, fmt.Errorf("用户ID不能为空")
	}

	_, _ = ppzModel.TbPpzUserModel.GetOrCreateByUid(req.Uid)

	err := ppzModel.TbPpzUserModel.BanDriver(req.Uid, req.BanReason)
	if err != nil {
		return nil, fmt.Errorf("封禁司机失败: %w", err)
	}

	err = ppzModel.TbPpzCarsModel.RejectAllCarsByUid(req.Uid)
	if err != nil {
		return nil, fmt.Errorf("封禁成功，但车辆状态更新失败: %w", err)
	}

	return nil, nil
}

// UnbanDriver 解封司机
// 说明：
//   - 将司机状态恢复为正常
//   - 车辆状态不会自动恢复，需要司机重新提交审核
func (b *ppzAdminBusiness) UnbanDriver(ctx context.Context, req *ppzCs.UnbanDriverRequest) (*ppzCs.UnbanDriverResponse, error) {
	if req.Uid == 0 {
		return nil, fmt.Errorf("用户ID不能为空")
	}

	driver, err := ppzModel.TbPpzUserModel.GetByUid(req.Uid)
	if err != nil {
		return nil, fmt.Errorf("该司机不存在")
	}

	if driver.DriverStatus != ppzModel.DriverStatusBanned {
		return nil, fmt.Errorf("该司机未被封禁")
	}

	err = ppzModel.TbPpzUserModel.UnbanDriver(req.Uid)
	if err != nil {
		return nil, fmt.Errorf("解封司机失败: %w", err)
	}

	return nil, nil
}

// GetCarDetail 获取车辆详情
func (b *ppzAdminBusiness) GetCarDetail(ctx context.Context, req *ppzCs.GetCarDetailRequest) (*ppzCs.GetCarDetailResponse, error) {
	if req.CarId <= 0 {
		return nil, fmt.Errorf("车辆ID不能为空")
	}

	car, err := ppzModel.TbPpzCarsModel.GetById(req.CarId)
	if err != nil {
		return nil, fmt.Errorf("车辆不存在: %w", err)
	}

	return &ppzCs.GetCarDetailResponse{
		Car: car,
	}, nil
}
