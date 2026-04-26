// Package ppz 提供拼拼坐后台管理相关的业务逻辑
// 包括司机概览统计、司机列表、封禁/解封司机、车辆详情等功能
package ppz

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	ppzCs "github.com/armylong/armylong-go/internal/cs/ppz"
	ppzModel "github.com/armylong/armylong-go/internal/model/ppz"
	"github.com/armylong/armylong-go/internal/model/user"
	"github.com/armylong/go-library/service/sqlite"
)

type ppzAdminBusiness struct{}

var PpzAdminBusiness = &ppzAdminBusiness{}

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

	totalCars, err := ppzModel.TbPpzCarsModel.CountCars()
	if err != nil {
		totalCars = 0
	}

	return &ppzCs.OverviewStatsResponse{
		TotalDrivers:  totalDrivers,
		BannedDrivers: bannedDrivers,
		TotalCars:     totalCars,
	}, nil
}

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
				CarId:        car.CarId,
				CarModel:     car.CarModel,
				AuditStatus:  2,
				ReviewStatus: 2,
			})
			approvedCarCount++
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

func (b *ppzAdminBusiness) BanDriver(ctx context.Context, req *ppzCs.BanDriverRequest) (*ppzCs.BanDriverResponse, error) {
	if req.Uid == 0 {
		return nil, fmt.Errorf("用户ID不能为空")
	}

	_, _ = ppzModel.TbPpzUserModel.GetOrCreateByUid(req.Uid)

	err := ppzModel.TbPpzUserModel.BanDriver(req.Uid, req.BanReason)
	if err != nil {
		return nil, fmt.Errorf("封禁司机失败: %w", err)
	}

	err = b.rejectAllAuditsByUid(req.Uid)
	if err != nil {
		return nil, fmt.Errorf("封禁成功，但车辆审核状态更新失败: %w", err)
	}

	return nil, nil
}

func (b *ppzAdminBusiness) rejectAllAuditsByUid(uid int64) error {
	var audits []*ppzModel.TbPpzCarAudit
	err := sqlite.DB.Find(ppzModel.TbPpzCarAuditModel.TableName(), &audits, "uid = ? AND audit_status > 0 ORDER BY created_at DESC", uid)
	if err != nil {
		return err
	}

	for _, audit := range audits {
		if audit.AuditStatus == ppzModel.AuditStatusPending || audit.AuditStatus == ppzModel.AuditStatusApproved {
			audit.AuditStatus = ppzModel.AuditStatusRejected
			err := ppzModel.TbPpzCarAuditModel.Update(audit)
			if err != nil {
				continue
			}
			_, _ = ppzModel.TbPpzCarAuditLogModel.CreateFromAudit(audit)
		}
	}

	return nil
}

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

func (b *ppzAdminBusiness) GetCarDetail(ctx context.Context, req *ppzCs.GetCarDetailRequest) (*ppzCs.GetCarDetailResponse, error) {
	var audit *ppzModel.TbPpzCarAudit
	var err error

	if req.AuditId > 0 {
		audit, err = ppzModel.TbPpzCarAuditModel.GetById(req.AuditId)
		if err != nil || audit == nil {
			if req.CarId > 0 {
				audit, err = ppzModel.TbPpzCarAuditModel.GetByUidAndCarId(0, req.CarId)
				if err != nil || audit == nil {
					car, err := ppzModel.TbPpzCarsModel.GetById(req.CarId)
					if err != nil || car == nil {
						return nil, fmt.Errorf("车辆不存在: %w", err)
					}
					return &ppzCs.GetCarDetailResponse{
						Car: &ppzCs.CarAuditDetail{
							AuditId:      0,
							CarId:        car.CarId,
							Uid:          car.Uid,
							CarModel:     car.CarModel,
							LicensePhoto: car.LicensePhoto,
							DriverPhoto:  car.DriverPhoto,
							Seats:        car.Seats,
							CarPhoto:     car.CarPhoto,
							Description:  car.Description,
							AuditStatus:  2,
							ReviewStatus: 2,
							AuditData:    nil,
							CreatedAt:    car.CreatedAt,
							UpdatedAt:    car.UpdatedAt,
						},
					}, nil
				}
			} else {
				return nil, errors.New("车辆不存在或无权限查看")
			}
		}
	} else if req.CarId > 0 {
		audit, err = ppzModel.TbPpzCarAuditModel.GetByUidAndCarId(0, req.CarId)
		if err != nil || audit == nil {
			car, err := ppzModel.TbPpzCarsModel.GetById(req.CarId)
			if err != nil || car == nil {
				return nil, fmt.Errorf("车辆不存在: %w", err)
			}
			return &ppzCs.GetCarDetailResponse{
				Car: &ppzCs.CarAuditDetail{
					AuditId:      0,
					CarId:        car.CarId,
					Uid:          car.Uid,
					CarModel:     car.CarModel,
					LicensePhoto: car.LicensePhoto,
					DriverPhoto:  car.DriverPhoto,
					Seats:        car.Seats,
					CarPhoto:     car.CarPhoto,
					Description:  car.Description,
					AuditStatus:  2,
					ReviewStatus: 2,
					AuditData:    nil,
					CreatedAt:    car.CreatedAt,
					UpdatedAt:    car.UpdatedAt,
				},
			}, nil
		}
	} else {
		return nil, errors.New("请提供车辆ID或审核ID")
	}

	carDetail := &ppzCs.CarAuditDetail{
		AuditId:      audit.AuditId,
		CarId:        audit.CarId,
		Uid:          audit.Uid,
		CarModel:     audit.AuditData.CarModel,
		LicensePhoto: audit.AuditData.LicensePhoto,
		DriverPhoto:  audit.AuditData.DriverPhoto,
		Seats:        audit.AuditData.Seats,
		CarPhoto:     audit.AuditData.CarPhoto,
		Description:  audit.AuditData.Description,
		AuditStatus:  audit.AuditStatus,
		ReviewStatus: audit.AuditStatus,
		AuditData:    audit.AuditData,
		CreatedAt:    audit.CreatedAt,
		UpdatedAt:    audit.UpdatedAt,
	}

	return &ppzCs.GetCarDetailResponse{
		Car: carDetail,
	}, nil
}

func (b *ppzAdminBusiness) ApproveCarAudit(ctx context.Context, auditId int64) error {
	return PpzAuditBusiness.ApproveCarAudit(ctx, auditId)
}

func (b *ppzAdminBusiness) RejectCarAudit(ctx context.Context, auditId int64) error {
	return PpzAuditBusiness.RejectCarAudit(ctx, auditId)
}
