// Package ppz 提供拼拼坐地图相关的Controller
// 路由路径: /ppz/ppz_map/*
// 部分接口需要登录认证
package ppz

import (
	"context"

	ppzBs "github.com/armylong/armylong-go/internal/business/ppz"
	"github.com/armylong/armylong-go/internal/common/auth"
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

// ActionUploadAddress 上传地址（新增或更新）
// 路由: POST /ppz/ppz_map/uploadAddress
// 说明: 有address_id则更新，无则新增，需要登录认证
func (c *PpzMapController) ActionUploadAddress(ctx context.Context, req *ppzCs.UploadAddressRequest) (*ppzCs.UploadAddressResponse, error) {
	uid := auth.LoginUid(ctx)
	return ppzBs.PpzMapBusiness.UploadAddress(ctx, uid, req)
}

// ActionAddressList 获取地址列表
// 路由: POST /ppz/ppz_map/addressList
// 说明: 获取当前用户的常用地址列表，需要登录认证
func (c *PpzMapController) ActionAddressList(ctx context.Context, req *ppzCs.AddressListRequest) (*ppzCs.AddressListResponse, error) {
	uid := auth.LoginUid(ctx)
	return ppzBs.PpzMapBusiness.GetAddressList(ctx, uid, req)
}

// ActionUpdateAddressSort 更新地址排序
// 路由: POST /ppz/ppz_map/updateAddressSort
// 说明: 更新地址的排序值，需要登录认证
func (c *PpzMapController) ActionUpdateAddressSort(ctx context.Context, req *ppzCs.UpdateAddressSortRequest) (*ppzCs.UpdateAddressSortResponse, error) {
	uid := auth.LoginUid(ctx)
	return ppzBs.PpzMapBusiness.UpdateAddressSort(ctx, uid, req)
}

// ActionDeleteAddress 删除地址
// 路由: POST /ppz/ppz_map/deleteAddress
// 说明: 删除指定地址，需要登录认证
func (c *PpzMapController) ActionDeleteAddress(ctx context.Context, req *ppzCs.DeleteAddressRequest) (*ppzCs.DeleteAddressResponse, error) {
	uid := auth.LoginUid(ctx)
	return ppzBs.PpzMapBusiness.DeleteAddress(ctx, uid, req)
}

// ActionGetAddressDetail 获取地址详情
// 路由: POST /ppz/ppz_map/getAddressDetail
// 说明: 获取指定地址的详情，需要登录认证
func (c *PpzMapController) ActionGetAddressDetail(ctx context.Context, req *ppzCs.GetAddressDetailRequest) (*ppzCs.GetAddressDetailResponse, error) {
	uid := auth.LoginUid(ctx)
	return ppzBs.PpzMapBusiness.GetAddressDetail(ctx, uid, req)
}
