package ppz

import (
	"context"

	ppzBiz "github.com/armylong/armylong-go/internal/business/ppz"
	ppzCs "github.com/armylong/armylong-go/internal/cs/ppz"
)

type BusinessRouteController struct{}

func (c *BusinessRouteController) ActionList(ctx context.Context, req *ppzCs.BusinessRouteListRequest) (*ppzCs.BusinessRouteListResponse, error) {
	return ppzBiz.BusinessRouteBusiness.List(ctx, req)
}

func (c *BusinessRouteController) ActionCreate(ctx context.Context, req *ppzCs.BusinessRouteCreateRequest) (*ppzCs.BusinessRouteCreateResponse, error) {
	return ppzBiz.BusinessRouteBusiness.Create(ctx, req)
}

func (c *BusinessRouteController) ActionUpdate(ctx context.Context, req *ppzCs.BusinessRouteUpdateRequest) (*ppzCs.BusinessRouteUpdateResponse, error) {
	return ppzBiz.BusinessRouteBusiness.Update(ctx, req)
}

func (c *BusinessRouteController) ActionGet(ctx context.Context, req *ppzCs.BusinessRouteGetRequest) (*ppzCs.BusinessRouteGetResponse, error) {
	return ppzBiz.BusinessRouteBusiness.Get(ctx, req)
}

func (c *BusinessRouteController) ActionDisable(ctx context.Context, req *ppzCs.BusinessRouteDisableRequest) (*ppzCs.BusinessRouteDisableResponse, error) {
	return ppzBiz.BusinessRouteBusiness.Disable(ctx, req)
}

func (c *BusinessRouteController) ActionEnable(ctx context.Context, req *ppzCs.BusinessRouteEnableRequest) (*ppzCs.BusinessRouteEnableResponse, error) {
	return ppzBiz.BusinessRouteBusiness.Enable(ctx, req)
}

func (c *BusinessRouteController) ActionDelete(ctx context.Context, req *ppzCs.BusinessRouteDeleteRequest) (*ppzCs.BusinessRouteDeleteResponse, error) {
	return ppzBiz.BusinessRouteBusiness.Delete(ctx, req)
}

type BusinessAreaControllerExt struct{}

func (c *BusinessAreaControllerExt) ActionListActive(ctx context.Context, req *ppzCs.BusinessAreaListActiveRequest) (*ppzCs.BusinessAreaListActiveResponse, error) {
	return ppzBiz.BusinessAreaBusiness.ListActive(ctx)
}
