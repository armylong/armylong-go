package ppz

import (
	"context"
	"fmt"

	ppzCs "github.com/armylong/armylong-go/internal/cs/ppz"
	ppzModel "github.com/armylong/armylong-go/internal/model/ppz"
)

type ppzBusinessAreaBusiness struct{}

var PpzBusinessAreaBusiness = &ppzBusinessAreaBusiness{}

func (b *ppzBusinessAreaBusiness) BusinessAreaList(ctx context.Context, req *ppzCs.BusinessAreaListRequest) (*ppzCs.BusinessAreaListResponse, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	offset := (req.Page - 1) * req.PageSize

	allAreas, err := ppzModel.TbPpzBusinessAreaModel.List(req.Status, req.Keyword)
	if err != nil {
		return nil, fmt.Errorf("获取运营区域列表失败: %w", err)
	}

	total := int64(len(allAreas))

	endIdx := int(offset) + req.PageSize
	if endIdx > len(allAreas) {
		endIdx = len(allAreas)
	}

	pageAreas := allAreas
	if int(offset) < len(allAreas) {
		pageAreas = allAreas[int(offset):endIdx]
	} else {
		pageAreas = []*ppzModel.TbPpzBusinessArea{}
	}

	areaList := make([]*ppzCs.BusinessAreaInfo, 0, len(pageAreas))
	for _, area := range pageAreas {
		areaList = append(areaList, &ppzCs.BusinessAreaInfo{
			AreaId:    area.AreaId,
			AreaName:  area.AreaName,
			AreaFence: area.AreaFence,
			Status:    area.Status,
			CreatedAt: area.CreatedAt,
			UpdatedAt: area.UpdatedAt,
		})
	}

	return &ppzCs.BusinessAreaListResponse{
		List:     areaList,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

func (b *ppzBusinessAreaBusiness) BusinessAreaGet(ctx context.Context, req *ppzCs.BusinessAreaGetRequest) (*ppzCs.BusinessAreaGetResponse, error) {
	if req.AreaId <= 0 {
		return nil, fmt.Errorf("区域ID不能为空")
	}

	area, err := ppzModel.TbPpzBusinessAreaModel.GetById(req.AreaId)
	if err != nil {
		return nil, fmt.Errorf("获取运营区域失败: %w", err)
	}

	if area.Status == ppzModel.BusinessAreaStatusDeleted {
		return nil, fmt.Errorf("该运营区域已被删除")
	}

	return &ppzCs.BusinessAreaGetResponse{
		Area: &ppzCs.BusinessAreaInfo{
			AreaId:    area.AreaId,
			AreaName:  area.AreaName,
			AreaFence: area.AreaFence,
			Status:    area.Status,
			CreatedAt: area.CreatedAt,
			UpdatedAt: area.UpdatedAt,
		},
	}, nil
}

func (b *ppzBusinessAreaBusiness) BusinessAreaCreate(ctx context.Context, req *ppzCs.BusinessAreaCreateRequest) (*ppzCs.BusinessAreaCreateResponse, error) {
	if req.AreaName == "" {
		return nil, fmt.Errorf("区域名称不能为空")
	}

	area := &ppzModel.TbPpzBusinessArea{
		AreaName:  req.AreaName,
		AreaFence: req.AreaFence,
		Status:    ppzModel.BusinessAreaStatusActive,
	}

	areaId, err := ppzModel.TbPpzBusinessAreaModel.Create(area)
	if err != nil {
		return nil, fmt.Errorf("创建运营区域失败: %w", err)
	}

	return &ppzCs.BusinessAreaCreateResponse{
		AreaId: areaId,
	}, nil
}

func (b *ppzBusinessAreaBusiness) BusinessAreaUpdate(ctx context.Context, req *ppzCs.BusinessAreaUpdateRequest) (*ppzCs.BusinessAreaUpdateResponse, error) {
	if req.AreaId <= 0 {
		return nil, fmt.Errorf("区域ID不能为空")
	}
	if req.AreaName == "" {
		return nil, fmt.Errorf("区域名称不能为空")
	}

	area, err := ppzModel.TbPpzBusinessAreaModel.GetById(req.AreaId)
	if err != nil {
		return nil, fmt.Errorf("运营区域不存在: %w", err)
	}

	if area.Status == ppzModel.BusinessAreaStatusDeleted {
		return nil, fmt.Errorf("该运营区域已被删除")
	}

	area.AreaName = req.AreaName
	if req.AreaFence != nil {
		area.AreaFence = req.AreaFence
	}

	err = ppzModel.TbPpzBusinessAreaModel.Update(area)
	if err != nil {
		return nil, fmt.Errorf("更新运营区域失败: %w", err)
	}

	return &ppzCs.BusinessAreaUpdateResponse{}, nil
}

func (b *ppzBusinessAreaBusiness) BusinessAreaDelete(ctx context.Context, req *ppzCs.BusinessAreaDeleteRequest) (*ppzCs.BusinessAreaDeleteResponse, error) {
	if req.AreaId <= 0 {
		return nil, fmt.Errorf("区域ID不能为空")
	}

	area, err := ppzModel.TbPpzBusinessAreaModel.GetById(req.AreaId)
	if err != nil {
		return nil, fmt.Errorf("运营区域不存在: %w", err)
	}

	if area.Status == ppzModel.BusinessAreaStatusDeleted {
		return nil, fmt.Errorf("该运营区域已被删除")
	}

	err = ppzModel.TbPpzBusinessAreaModel.Delete(req.AreaId)
	if err != nil {
		return nil, fmt.Errorf("删除运营区域失败: %w", err)
	}

	return &ppzCs.BusinessAreaDeleteResponse{}, nil
}

func (b *ppzBusinessAreaBusiness) BusinessAreaUpdateStatus(ctx context.Context, req *ppzCs.BusinessAreaStatusRequest) (*ppzCs.BusinessAreaStatusResponse, error) {
	if req.AreaId <= 0 {
		return nil, fmt.Errorf("区域ID不能为空")
	}
	if req.Status != ppzModel.BusinessAreaStatusActive && req.Status != ppzModel.BusinessAreaStatusDisabled {
		return nil, fmt.Errorf("无效的状态值")
	}

	area, err := ppzModel.TbPpzBusinessAreaModel.GetById(req.AreaId)
	if err != nil {
		return nil, fmt.Errorf("运营区域不存在: %w", err)
	}

	if area.Status == ppzModel.BusinessAreaStatusDeleted {
		return nil, fmt.Errorf("该运营区域已被删除")
	}

	err = ppzModel.TbPpzBusinessAreaModel.UpdateStatus(req.AreaId, req.Status)
	if err != nil {
		return nil, fmt.Errorf("更新运营区域状态失败: %w", err)
	}

	return &ppzCs.BusinessAreaStatusResponse{}, nil
}
