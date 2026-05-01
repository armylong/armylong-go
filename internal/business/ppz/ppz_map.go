package ppz

import (
	"context"
	"fmt"

	ppzCs "github.com/armylong/armylong-go/internal/cs/ppz"
	ppzModel "github.com/armylong/armylong-go/internal/model/ppz"
)

type ppzMapBusiness struct{}

var PpzMapBusiness = &ppzMapBusiness{}

func (b *ppzMapBusiness) UploadAddress(ctx context.Context, uid int64, req *ppzCs.UploadAddressRequest) (*ppzCs.UploadAddressResponse, error) {
	if req.MapType <= 0 {
		req.MapType = ppzModel.MapTypeStart
	}

	if req.AddressId > 0 {
		address, err := ppzModel.TbPpzMapAddressModel.GetByUidAndId(uid, req.AddressId)
		if err != nil {
			return nil, fmt.Errorf("地址不存在或无权限操作: %w", err)
		}

		address.MapType = req.MapType
		address.Remark = req.Remark
		address.GaodeData = req.GaodeData

		if err := ppzModel.TbPpzMapAddressModel.Update(address); err != nil {
			return nil, fmt.Errorf("更新地址失败: %w", err)
		}

		return &ppzCs.UploadAddressResponse{
			AddressId: address.AddressId,
		}, nil
	}

	newAddress := &ppzModel.TbPpzMapAddress{
		Uid:       uid,
		MapType:   req.MapType,
		Remark:    req.Remark,
		GaodeData: req.GaodeData,
		Status:    ppzModel.AddressStatusNormal,
	}

	addressId, err := ppzModel.TbPpzMapAddressModel.Create(newAddress)
	if err != nil {
		return nil, fmt.Errorf("创建地址失败: %w", err)
	}

	return &ppzCs.UploadAddressResponse{
		AddressId: addressId,
	}, nil
}

func (b *ppzMapBusiness) GetAddressList(ctx context.Context, uid int64, req *ppzCs.AddressListRequest) (*ppzCs.AddressListResponse, error) {
	response := &ppzCs.AddressListResponse{
		List:      make([]*ppzCs.AddressListItem, 0),
		StartList: make([]*ppzCs.AddressListItem, 0),
		DestList:  make([]*ppzCs.AddressListItem, 0),
	}

	allAddresses, err := ppzModel.TbPpzMapAddressModel.ListByUid(uid)
	if err != nil {
		return nil, fmt.Errorf("获取地址列表失败: %w", err)
	}

	for _, addr := range allAddresses {
		item := &ppzCs.AddressListItem{
			AddressId: addr.AddressId,
			MapType:   addr.MapType,
			Remark:    addr.Remark,
			GaodeData: addr.GaodeData,
			Sort:      addr.Sort,
		}
		response.List = append(response.List, item)

		if addr.MapType == ppzModel.MapTypeStart {
			response.StartList = append(response.StartList, item)
		} else if addr.MapType == ppzModel.MapTypeDest {
			response.DestList = append(response.DestList, item)
		}
	}

	return response, nil
}

func (b *ppzMapBusiness) UpdateAddressSort(ctx context.Context, uid int64, req *ppzCs.UpdateAddressSortRequest) (*ppzCs.UpdateAddressSortResponse, error) {
	if req.AddressId <= 0 {
		return nil, fmt.Errorf("地址ID不能为空")
	}

	err := ppzModel.TbPpzMapAddressModel.UpdateSort(uid, req.AddressId, req.NewSort)
	if err != nil {
		return nil, fmt.Errorf("更新排序失败: %w", err)
	}

	return &ppzCs.UpdateAddressSortResponse{}, nil
}

func (b *ppzMapBusiness) DeleteAddress(ctx context.Context, uid int64, req *ppzCs.DeleteAddressRequest) (*ppzCs.DeleteAddressResponse, error) {
	if req.AddressId <= 0 {
		return nil, fmt.Errorf("地址ID不能为空")
	}

	err := ppzModel.TbPpzMapAddressModel.Delete(uid, req.AddressId)
	if err != nil {
		return nil, fmt.Errorf("删除地址失败: %w", err)
	}

	return &ppzCs.DeleteAddressResponse{}, nil
}

func (b *ppzMapBusiness) GetAddressDetail(ctx context.Context, uid int64, req *ppzCs.GetAddressDetailRequest) (*ppzCs.GetAddressDetailResponse, error) {
	if req.AddressId <= 0 {
		return nil, fmt.Errorf("地址ID不能为空")
	}

	address, err := ppzModel.TbPpzMapAddressModel.GetById(req.AddressId)
	if err != nil {
		return nil, fmt.Errorf("获取地址详情失败: %w", err)
	}

	if address == nil || address.Uid != uid || address.Status != ppzModel.AddressStatusNormal {
		return nil, fmt.Errorf("地址不存在或无权限")
	}

	return &ppzCs.GetAddressDetailResponse{
		AddressId: address.AddressId,
		MapType:   address.MapType,
		Remark:    address.Remark,
		GaodeData: address.GaodeData,
		Sort:      address.Sort,
	}, nil
}
