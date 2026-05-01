package ppz

import (
	"context"
	"errors"
	"fmt"

	ppzCs "github.com/armylong/armylong-go/internal/cs/ppz"
	ppzModel "github.com/armylong/armylong-go/internal/model/ppz"
)

type businessRouteBusiness struct{}

var BusinessRouteBusiness = &businessRouteBusiness{}

func (b *businessRouteBusiness) List(ctx context.Context, req *ppzCs.BusinessRouteListRequest) (*ppzCs.BusinessRouteListResponse, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	offset := (req.Page - 1) * req.PageSize

	total, err := ppzModel.TbPpzBusinessRouteModel.Count(req.Status, req.Keyword)
	if err != nil {
		return nil, fmt.Errorf("获取运营路线数量失败: %w", err)
	}

	routes, err := ppzModel.TbPpzBusinessRouteModel.List(req.Status, req.Keyword, req.PageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("获取运营路线列表失败: %w", err)
	}

	areaCache := make(map[int64]string)
	getAreaName := func(areaId int64) string {
		if areaId == 0 {
			return "-"
		}
		if name, ok := areaCache[areaId]; ok {
			return name
		}
		area, err := ppzModel.TbPpzBusinessAreaModel.GetById(areaId)
		if err != nil || area == nil {
			areaCache[areaId] = "-"
			return "-"
		}
		areaCache[areaId] = area.AreaName
		return area.AreaName
	}

	list := make([]*ppzCs.BusinessRouteItem, 0, len(routes))
	for _, route := range routes {
		list = append(list, &ppzCs.BusinessRouteItem{
			RouteId:   route.RouteId,
			RouteName: route.RouteName,
			AAreaId:   route.AAreaId,
			BAreaId:   route.BAreaId,
			AAreaName: getAreaName(route.AAreaId),
			BAreaName: getAreaName(route.BAreaId),
			Status:    route.Status,
			CreatedAt: route.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt: route.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &ppzCs.BusinessRouteListResponse{
		List:     list,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

func (b *businessRouteBusiness) Create(ctx context.Context, req *ppzCs.BusinessRouteCreateRequest) (*ppzCs.BusinessRouteCreateResponse, error) {
	if req.RouteName == "" {
		return nil, errors.New("路线名称不能为空")
	}
	if req.AAreaId == 0 {
		return nil, errors.New("请选择A点")
	}
	if req.BAreaId == 0 {
		return nil, errors.New("请选择B点")
	}

	aArea, err := ppzModel.TbPpzBusinessAreaModel.GetById(req.AAreaId)
	if err != nil || aArea == nil || aArea.Status == ppzModel.BusinessAreaStatusDeleted {
		return nil, errors.New("A点区域不存在或已删除")
	}

	bArea, err := ppzModel.TbPpzBusinessAreaModel.GetById(req.BAreaId)
	if err != nil || bArea == nil || bArea.Status == ppzModel.BusinessAreaStatusDeleted {
		return nil, errors.New("B点区域不存在或已删除")
	}

	status := ppzModel.BusinessRouteStatusNormal
	if req.Status == ppzModel.BusinessRouteStatusDisabled {
		status = ppzModel.BusinessRouteStatusDisabled
	}

	route := &ppzModel.TbPpzBusinessRoute{
		RouteName: req.RouteName,
		AAreaId:   req.AAreaId,
		BAreaId:   req.BAreaId,
		Status:    status,
	}

	routeId, err := ppzModel.TbPpzBusinessRouteModel.Create(route)
	if err != nil {
		return nil, fmt.Errorf("创建运营路线失败: %w", err)
	}

	return &ppzCs.BusinessRouteCreateResponse{
		RouteId: routeId,
	}, nil
}

func (b *businessRouteBusiness) Update(ctx context.Context, req *ppzCs.BusinessRouteUpdateRequest) (*ppzCs.BusinessRouteUpdateResponse, error) {
	if req.RouteId == 0 {
		return nil, errors.New("路线ID不能为空")
	}
	if req.RouteName == "" {
		return nil, errors.New("路线名称不能为空")
	}
	if req.AAreaId == 0 {
		return nil, errors.New("请选择A点")
	}
	if req.BAreaId == 0 {
		return nil, errors.New("请选择B点")
	}

	route, err := ppzModel.TbPpzBusinessRouteModel.GetById(req.RouteId)
	if err != nil {
		return nil, errors.New("运营路线不存在")
	}

	if route.Status == ppzModel.BusinessRouteStatusDeleted {
		return nil, errors.New("该运营路线已删除")
	}

	aArea, err := ppzModel.TbPpzBusinessAreaModel.GetById(req.AAreaId)
	if err != nil || aArea == nil || aArea.Status == ppzModel.BusinessAreaStatusDeleted {
		return nil, errors.New("A点区域不存在或已删除")
	}

	bArea, err := ppzModel.TbPpzBusinessAreaModel.GetById(req.BAreaId)
	if err != nil || bArea == nil || bArea.Status == ppzModel.BusinessAreaStatusDeleted {
		return nil, errors.New("B点区域不存在或已删除")
	}

	route.RouteName = req.RouteName
	route.AAreaId = req.AAreaId
	route.BAreaId = req.BAreaId
	if req.Status == ppzModel.BusinessRouteStatusNormal || req.Status == ppzModel.BusinessRouteStatusDisabled {
		route.Status = req.Status
	}

	err = ppzModel.TbPpzBusinessRouteModel.Update(route)
	if err != nil {
		return nil, fmt.Errorf("更新运营路线失败: %w", err)
	}

	return &ppzCs.BusinessRouteUpdateResponse{}, nil
}

func (b *businessRouteBusiness) Get(ctx context.Context, req *ppzCs.BusinessRouteGetRequest) (*ppzCs.BusinessRouteGetResponse, error) {
	if req.RouteId == 0 {
		return nil, errors.New("路线ID不能为空")
	}

	route, err := ppzModel.TbPpzBusinessRouteModel.GetById(req.RouteId)
	if err != nil {
		return nil, errors.New("运营路线不存在")
	}

	if route.Status == ppzModel.BusinessRouteStatusDeleted {
		return nil, errors.New("该运营路线已删除")
	}

	getAreaName := func(areaId int64) string {
		if areaId == 0 {
			return "-"
		}
		area, err := ppzModel.TbPpzBusinessAreaModel.GetById(areaId)
		if err != nil || area == nil {
			return "-"
		}
		return area.AreaName
	}

	return &ppzCs.BusinessRouteGetResponse{
		Route: &ppzCs.BusinessRouteItem{
			RouteId:   route.RouteId,
			RouteName: route.RouteName,
			AAreaId:   route.AAreaId,
			BAreaId:   route.BAreaId,
			AAreaName: getAreaName(route.AAreaId),
			BAreaName: getAreaName(route.BAreaId),
			Status:    route.Status,
			CreatedAt: route.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt: route.UpdatedAt.Format("2006-01-02 15:04:05"),
		},
	}, nil
}

func (b *businessRouteBusiness) Disable(ctx context.Context, req *ppzCs.BusinessRouteDisableRequest) (*ppzCs.BusinessRouteDisableResponse, error) {
	if req.RouteId == 0 {
		return nil, errors.New("路线ID不能为空")
	}

	route, err := ppzModel.TbPpzBusinessRouteModel.GetById(req.RouteId)
	if err != nil {
		return nil, errors.New("运营路线不存在")
	}

	if route.Status == ppzModel.BusinessRouteStatusDeleted {
		return nil, errors.New("该运营路线已删除")
	}

	if route.Status == ppzModel.BusinessRouteStatusDisabled {
		return nil, errors.New("该运营路线已停用")
	}

	err = ppzModel.TbPpzBusinessRouteModel.Disable(req.RouteId)
	if err != nil {
		return nil, fmt.Errorf("停用运营路线失败: %w", err)
	}

	return &ppzCs.BusinessRouteDisableResponse{}, nil
}

func (b *businessRouteBusiness) Enable(ctx context.Context, req *ppzCs.BusinessRouteEnableRequest) (*ppzCs.BusinessRouteEnableResponse, error) {
	if req.RouteId == 0 {
		return nil, errors.New("路线ID不能为空")
	}

	route, err := ppzModel.TbPpzBusinessRouteModel.GetById(req.RouteId)
	if err != nil {
		return nil, errors.New("运营路线不存在")
	}

	if route.Status == ppzModel.BusinessRouteStatusDeleted {
		return nil, errors.New("该运营路线已删除")
	}

	if route.Status == ppzModel.BusinessRouteStatusNormal {
		return nil, errors.New("该运营路线已启用")
	}

	err = ppzModel.TbPpzBusinessRouteModel.Enable(req.RouteId)
	if err != nil {
		return nil, fmt.Errorf("启用运营路线失败: %w", err)
	}

	return &ppzCs.BusinessRouteEnableResponse{}, nil
}

func (b *businessRouteBusiness) Delete(ctx context.Context, req *ppzCs.BusinessRouteDeleteRequest) (*ppzCs.BusinessRouteDeleteResponse, error) {
	if req.RouteId == 0 {
		return nil, errors.New("路线ID不能为空")
	}

	route, err := ppzModel.TbPpzBusinessRouteModel.GetById(req.RouteId)
	if err != nil {
		return nil, errors.New("运营路线不存在")
	}

	if route.Status == ppzModel.BusinessRouteStatusDeleted {
		return nil, errors.New("该运营路线已删除")
	}

	err = ppzModel.TbPpzBusinessRouteModel.Delete(req.RouteId)
	if err != nil {
		return nil, fmt.Errorf("删除运营路线失败: %w", err)
	}

	return &ppzCs.BusinessRouteDeleteResponse{}, nil
}

func (b *businessRouteBusiness) Options(ctx context.Context, req *ppzCs.BusinessAreaOptionRequest) (*ppzCs.BusinessAreaOptionResponse, error) {
	areas, err := ppzModel.TbPpzBusinessAreaModel.List(1, "", 1000, 0)
	if err != nil {
		return nil, fmt.Errorf("获取运营区域列表失败: %w", err)
	}

	list := make([]*ppzCs.BusinessAreaOptionItem, 0, len(areas))
	for _, area := range areas {
		list = append(list, &ppzCs.BusinessAreaOptionItem{
			AreaId:   area.AreaId,
			AreaName: area.AreaName,
		})
	}

	return &ppzCs.BusinessAreaOptionResponse{
		List: list,
	}, nil
}
