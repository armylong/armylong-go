// Package ppz 提供拼拼坐地图相关的Controller
// 路由路径: /ppz/ppz_map/*
// 不需要登录认证
package ppz

import (
	"context"

	ppzBs "github.com/armylong/armylong-go/internal/business/ppz"
	ppzCs "github.com/armylong/armylong-go/internal/cs/ppz"
	confLibrary "github.com/armylong/go-library/service/conf"
)

// PpzMapController 拼拼坐地图控制器
type PpzMapController struct{}

// ActionGetGaodeMapKey 获取高德地图Key
// 路由: POST /ppz/ppz_map/getGaodeMapKey
// 说明: 获取高德地图JavaScript API Key，不需要登录
func (c *PpzMapController) ActionGetGaodeMapKey(ctx context.Context, req *ppzCs.GetGaodeMapKeyRequest) (*ppzCs.GetGaodeMapKeyResponse, error) {
	return &ppzCs.GetGaodeMapKeyResponse{
		Key: confLibrary.GetString("gaode-map-ppz-web.key"),
	}, nil
}

// ActionGetRegeo 逆地理编码（经纬度转地址）
// 路由: POST /ppz/ppz_map/getRegeo
// 说明: 根据经纬度获取地址信息，后端代理高德Web服务API
func (c *PpzMapController) ActionGetRegeo(ctx context.Context, req *ppzCs.GetRegeoRequest) (*ppzCs.GetRegeoResponse, error) {
	return ppzBs.PpzMapBusiness.GetRegeo(ctx, req)
}

// ActionSearchPoi 地址搜索（关键字搜索POI）
// 路由: POST /ppz/ppz_map/searchPoi
// 说明: 根据关键字搜索地址列表，后端代理高德Web服务API
func (c *PpzMapController) ActionSearchPoi(ctx context.Context, req *ppzCs.SearchPoiRequest) (*ppzCs.SearchPoiResponse, error) {
	return ppzBs.PpzMapBusiness.SearchPoi(ctx, req)
}
