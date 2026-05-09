// Package ppz 提供拼拼坐相关的通用业务逻辑
// 包括车辆管理、司机认证等核心功能
package ppz

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	ppzCs "github.com/armylong/armylong-go/internal/cs/ppz"
	ppzModel "github.com/armylong/armylong-go/internal/model/ppz"
)

type ppzBusiness struct{}

var PpzBusiness = &ppzBusiness{}

func (b *ppzBusiness) checkDriverStatus(ctx context.Context, uid int64) error {
	isDriverBanned, err := ppzModel.TbPpzUserModel.IsDriverBanned(uid)
	if err != nil {
		return fmt.Errorf("检查用户状态失败: %w", err)
	}
	if isDriverBanned {
		return errors.New("您的司机状态异常, 不能管理车辆, 如有需要请联系客服")
	}
	return nil
}

func (b *ppzBusiness) GetPpzUserInfo(ctx context.Context, uid int64) (*ppzCs.GetPpzUserInfoResponse, error) {
	if uid == 0 {
		return nil, errors.New("请先登录")
	}

	user, err := ppzModel.TbPpzUserModel.GetOrCreateByUid(uid)
	if err != nil {
		return nil, fmt.Errorf("获取用户信息失败: %w", err)
	}

	return &ppzCs.GetPpzUserInfoResponse{
		CarCount:     user.CarCount,
		Status:       user.Status,
		DriverStatus: user.DriverStatus,
	}, nil
}

func (b *ppzBusiness) AddMyCar(ctx context.Context, uid int64, req *ppzCs.AddMyCarRequest) (*ppzCs.AddMyCarResponse, error) {
	return PpzAuditBusiness.AddMyCar(ctx, uid, req)
}

func (b *ppzBusiness) GetMyCars(ctx context.Context, uid int64, req *ppzCs.GetMyCarsRequest) (*ppzCs.GetMyCarsResponse, error) {
	return PpzAuditBusiness.GetMyCars(ctx, uid, req)
}

func (b *ppzBusiness) DeleteMyCar(ctx context.Context, uid int64, req *ppzCs.DeleteMyCarRequest) (*ppzCs.DeleteMyCarResponse, error) {
	return PpzAuditBusiness.DeleteMyCar(ctx, uid, req)
}

func (b *ppzBusiness) CheckDriver(ctx context.Context, uid int64) (*ppzCs.CheckDriverResponse, error) {
	return PpzAuditBusiness.CheckDriver(ctx, uid)
}

func (b *ppzBusiness) EditMyCar(ctx context.Context, uid int64, req *ppzCs.EditMyCarRequest) (*ppzCs.EditMyCarResponse, error) {
	return PpzAuditBusiness.EditMyCar(ctx, uid, req)
}

func (b *ppzBusiness) GetMyCarDetail(ctx context.Context, uid int64, req *ppzCs.GetCarDetailRequest) (*ppzCs.GetCarDetailResponse, error) {
	if uid == 0 {
		return nil, errors.New("请先登录")
	}

	if err := b.checkDriverStatus(ctx, uid); err != nil {
		return nil, err
	}

	var audit *ppzModel.TbPpzCarAudit
	var err error

	if req.AuditId > 0 {
		audit, err = ppzModel.TbPpzCarAuditModel.GetByUidAndId(uid, req.AuditId)
		if err != nil || audit == nil {
			return nil, errors.New("车辆不存在或无权限查看")
		}
	} else if req.CarId > 0 {
		audit, err = ppzModel.TbPpzCarAuditModel.GetByUidAndCarId(uid, req.CarId)
		if err != nil || audit == nil {
			car, err := ppzModel.TbPpzCarsModel.GetByUidAndId(uid, req.CarId)
			if err != nil || car == nil {
				return nil, fmt.Errorf("车辆不存在: %w", err)
			}
			return &ppzCs.GetCarDetailResponse{
				Car: &ppzCs.CarAuditDetail{
					AuditId:            0,
					CarId:              car.CarId,
					Uid:                car.Uid,
					CarModel:           car.CarModel,
					CarLicensePhoto:    car.CarLicensePhoto,
					DriverLicensePhoto: car.DriverLicensePhoto,
					LicensePlate:       car.LicensePlate,
					CarColor:           car.CarColor,
					Seats:              car.Seats,
					CarPhoto:           car.CarPhoto,
					Description:        car.Description,
					AuditStatus:        2,
					ReviewStatus:       2,
					AuditData:          nil,
					CreatedAt:          car.CreatedAt,
					UpdatedAt:          car.UpdatedAt,
				},
			}, nil
		}
	} else {
		return nil, errors.New("请提供车辆ID或审核ID")
	}

	carDetail := &ppzCs.CarAuditDetail{
		AuditId:            audit.AuditId,
		CarId:              audit.CarId,
		Uid:                audit.Uid,
		CarModel:           audit.AuditData.CarModel,
		CarLicensePhoto:    audit.AuditData.CarLicensePhoto,
		DriverLicensePhoto: audit.AuditData.DriverLicensePhoto,
		LicensePlate:       audit.AuditData.LicensePlate,
		CarColor:           audit.AuditData.CarColor,
		Seats:              audit.AuditData.Seats,
		CarPhoto:           audit.AuditData.CarPhoto,
		Description:        audit.AuditData.Description,
		AuditStatus:        audit.AuditStatus,
		ReviewStatus:       audit.AuditStatus,
		AuditReason:        audit.AuditReason,
		AuditData:          audit.AuditData,
		CreatedAt:          audit.CreatedAt,
		UpdatedAt:          audit.UpdatedAt,
	}

	return &ppzCs.GetCarDetailResponse{
		Car: carDetail,
	}, nil
}

func (b *ppzBusiness) GetAddressPickerData(ctx context.Context, uid int64) (*ppzCs.AddressPickerDataResponse, error) {
	resp := &ppzCs.AddressPickerDataResponse{
		RecentStart: make([]*ppzCs.RecentAddressItem, 0),
		RecentDest:  make([]*ppzCs.RecentAddressItem, 0),
		SavedList:   make([]*ppzCs.AddressListItem, 0),
	}

	orders, err := ppzModel.TbPpzOrderModel.ListRecentByUid(uid, 3)
	if err != nil {
		return nil, fmt.Errorf("获取最近订单失败: %w", err)
	}

	seenStart := make(map[string]bool)
	seenDest := make(map[string]bool)
	for _, order := range orders {
		if order.StartGaodeData != nil && order.StartRemark != "" {
			key := order.StartRemark
			if !seenStart[key] {
				seenStart[key] = true
				gaodeBytes, _ := json.Marshal(order.StartGaodeData)
				resp.RecentStart = append(resp.RecentStart, &ppzCs.RecentAddressItem{
					Remark:    order.StartRemark,
					GaodeData: gaodeBytes,
				})
			}
		}
		if order.DestGaodeData != nil && order.DestRemark != "" {
			key := order.DestRemark
			if !seenDest[key] {
				seenDest[key] = true
				gaodeBytes, _ := json.Marshal(order.DestGaodeData)
				resp.RecentDest = append(resp.RecentDest, &ppzCs.RecentAddressItem{
					Remark:    order.DestRemark,
					GaodeData: gaodeBytes,
				})
			}
		}
	}

	addresses, err := ppzModel.TbPpzMapAddressModel.ListByUid(uid)
	if err != nil {
		return nil, fmt.Errorf("获取常用地址失败: %w", err)
	}

	for _, addr := range addresses {
		resp.SavedList = append(resp.SavedList, &ppzCs.AddressListItem{
			AddressId: addr.AddressId,
			Remark:    addr.Remark,
			GaodeData: addr.GaodeData,
			Sort:      addr.Sort,
		})
	}

	return resp, nil
}
