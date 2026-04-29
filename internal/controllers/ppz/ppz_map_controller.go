package ppz

import (
	"context"

	ppzBs "github.com/armylong/armylong-go/internal/business/ppz"
	ppzCs "github.com/armylong/armylong-go/internal/cs/ppz"
	"github.com/armylong/armylong-go/internal/middlewares"
)

type PpzMapController struct{}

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
