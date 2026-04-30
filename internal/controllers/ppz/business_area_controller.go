package ppz

import (
	"context"

	ppzBiz "github.com/armylong/armylong-go/internal/business/ppz"
	ppzCs "github.com/armylong/armylong-go/internal/cs/ppz"
)

type BusinessAreaController struct{}

func (c *BusinessAreaController) ActionList(ctx context.Context, req *ppzCs.BusinessAreaListRequest) (*ppzCs.BusinessAreaListResponse, error) {
	return ppzBiz.BusinessAreaBusiness.List(ctx, req)
}

func (c *BusinessAreaController) ActionCreate(ctx context.Context, req *ppzCs.BusinessAreaCreateRequest) (*ppzCs.BusinessAreaCreateResponse, error) {
	return ppzBiz.BusinessAreaBusiness.Create(ctx, req)
}

func (c *BusinessAreaController) ActionUpdate(ctx context.Context, req *ppzCs.BusinessAreaUpdateRequest) (*ppzCs.BusinessAreaUpdateResponse, error) {
	return ppzBiz.BusinessAreaBusiness.Update(ctx, req)
}

func (c *BusinessAreaController) ActionGet(ctx context.Context, req *ppzCs.BusinessAreaGetRequest) (*ppzCs.BusinessAreaGetResponse, error) {
	return ppzBiz.BusinessAreaBusiness.Get(ctx, req)
}

func (c *BusinessAreaController) ActionDisable(ctx context.Context, req *ppzCs.BusinessAreaDisableRequest) (*ppzCs.BusinessAreaDisableResponse, error) {
	return ppzBiz.BusinessAreaBusiness.Disable(ctx, req)
}

func (c *BusinessAreaController) ActionEnable(ctx context.Context, req *ppzCs.BusinessAreaEnableRequest) (*ppzCs.BusinessAreaEnableResponse, error) {
	return ppzBiz.BusinessAreaBusiness.Enable(ctx, req)
}

func (c *BusinessAreaController) ActionDelete(ctx context.Context, req *ppzCs.BusinessAreaDeleteRequest) (*ppzCs.BusinessAreaDeleteResponse, error) {
	return ppzBiz.BusinessAreaBusiness.Delete(ctx, req)
}
