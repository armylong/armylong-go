package ppz

import (
	"context"

	ppzBs "github.com/armylong/armylong-go/internal/business/ppz"
	"github.com/armylong/armylong-go/internal/middlewares"
	ppzCs "github.com/armylong/armylong-go/internal/cs/ppz"
	confLibrary "github.com/armylong/go-library/service/conf"
)

type PpzMapController struct{}

func (c *PpzMapController) ActionGetGaodeMapKey(ctx context.Context, req *ppzCs.GetGaodeMapKeyRequest) (*ppzCs.GetGaodeMapKeyResponse, error) {
	return &ppzCs.GetGaodeMapKeyResponse{
		Key: confLibrary.GetString("gaode-map-ppz-web.key"),
	}, nil
}

func (c *PpzMapController) ActionGetRegeo(ctx context.Context, req *ppzCs.GetRegeoRequest) (*ppzCs.GetRegeoResponse, error) {
	return ppzBs.PpzMapBusiness.GetRegeo(ctx, req)
}

func (c *PpzMapController) ActionSearchPoi(ctx context.Context, req *ppzCs.SearchPoiRequest) (*ppzCs.SearchPoiResponse, error) {
	return ppzBs.PpzMapBusiness.SearchPoi(ctx, req)
}

func (c *PpzMapController) ActionUploadAddress(ctx context.Context, req *ppzCs.UploadAddressRequest) (*ppzCs.UploadAddressResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	return ppzBs.PpzMapBusiness.UploadAddress(ctx, uid, req)
}

func (c *PpzMapController) ActionAddressList(ctx context.Context, req *ppzCs.AddressListRequest) (*ppzCs.AddressListResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	return ppzBs.PpzMapBusiness.GetAddressList(ctx, uid, req)
}

func (c *PpzMapController) ActionUpdateAddressSort(ctx context.Context, req *ppzCs.UpdateAddressSortRequest) (*ppzCs.UpdateAddressSortResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	return ppzBs.PpzMapBusiness.UpdateAddressSort(ctx, uid, req)
}

func (c *PpzMapController) ActionDeleteAddress(ctx context.Context, req *ppzCs.DeleteAddressRequest) (*ppzCs.DeleteAddressResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	return ppzBs.PpzMapBusiness.DeleteAddress(ctx, uid, req)
}

func (c *PpzMapController) ActionGetAddressDetail(ctx context.Context, req *ppzCs.GetAddressDetailRequest) (*ppzCs.GetAddressDetailResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	return ppzBs.PpzMapBusiness.GetAddressDetail(ctx, uid, req)
}

func (c *PpzMapController) ActionSearchDistrict(ctx context.Context, req *ppzCs.SearchDistrictRequest) (*ppzCs.SearchDistrictResponse, error) {
	if req.Subdistrict <= 0 {
		req.Subdistrict = 1
	}
	if req.Extensions == "" {
		req.Extensions = "base"
	}
	return ppzBs.PpzMapBusiness.SearchDistrict(ctx, req)
}
