package ppz

import (
	"context"

	ppzBiz "github.com/armylong/armylong-go/internal/business/ppz"
	"github.com/armylong/armylong-go/internal/middlewares"
	ppzCs "github.com/armylong/armylong-go/internal/cs/ppz"
)

type PpzController struct{}

func (c *PpzController) ActionGetPpzUserInfo(ctx context.Context, req *ppzCs.GetPpzUserInfoRequest) (*ppzCs.GetPpzUserInfoResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	return ppzBiz.PpzBusiness.GetPpzUserInfo(ctx, uid)
}

func (c *PpzController) ActionAddMyCar(ctx context.Context, req *ppzCs.AddMyCarRequest) (*ppzCs.AddMyCarResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	return ppzBiz.PpzBusiness.AddMyCar(ctx, uid, req)
}

func (c *PpzController) ActionGetMyCars(ctx context.Context, req *ppzCs.GetMyCarsRequest) (*ppzCs.GetMyCarsResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	return ppzBiz.PpzBusiness.GetMyCars(ctx, uid, req)
}

func (c *PpzController) ActionDeleteMyCar(ctx context.Context, req *ppzCs.DeleteMyCarRequest) (*ppzCs.DeleteMyCarResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	return ppzBiz.PpzBusiness.DeleteMyCar(ctx, uid, req)
}

func (c *PpzController) ActionEditMyCar(ctx context.Context, req *ppzCs.EditMyCarRequest) (*ppzCs.EditMyCarResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	return ppzBiz.PpzBusiness.EditMyCar(ctx, uid, req)
}

func (c *PpzController) ActionGetMyCarDetail(ctx context.Context, req *ppzCs.GetCarDetailRequest) (*ppzCs.GetCarDetailResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	return ppzBiz.PpzBusiness.GetMyCarDetail(ctx, uid, req)
}

func (c *PpzController) ActionCheckDriver(ctx context.Context, req *struct{}) (*ppzCs.CheckDriverResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	return ppzBiz.PpzBusiness.CheckDriver(ctx, uid)
}

func (c *PpzController) ActionGetAddressPickerData(ctx context.Context, req *ppzCs.AddressPickerDataRequest) (*ppzCs.AddressPickerDataResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	return ppzBiz.PpzBusiness.GetAddressPickerData(ctx, uid)
}
