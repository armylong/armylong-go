package ppz

import (
	"context"

	ppzBs "github.com/armylong/armylong-go/internal/business/ppz"
	ppzCs "github.com/armylong/armylong-go/internal/cs/ppz"
)

type PpzBusinessAreaController struct{}

func (c *PpzBusinessAreaController) ActionBusinessAreaList(ctx context.Context, req *ppzCs.BusinessAreaListRequest) (*ppzCs.BusinessAreaListResponse, error) {
	return ppzBs.PpzBusinessAreaBusiness.BusinessAreaList(ctx, req)
}

func (c *PpzBusinessAreaController) ActionBusinessAreaGet(ctx context.Context, req *ppzCs.BusinessAreaGetRequest) (*ppzCs.BusinessAreaGetResponse, error) {
	return ppzBs.PpzBusinessAreaBusiness.BusinessAreaGet(ctx, req)
}

func (c *PpzBusinessAreaController) ActionBusinessAreaCreate(ctx context.Context, req *ppzCs.BusinessAreaCreateRequest) (*ppzCs.BusinessAreaCreateResponse, error) {
	return ppzBs.PpzBusinessAreaBusiness.BusinessAreaCreate(ctx, req)
}

func (c *PpzBusinessAreaController) ActionBusinessAreaUpdate(ctx context.Context, req *ppzCs.BusinessAreaUpdateRequest) (*ppzCs.BusinessAreaUpdateResponse, error) {
	return ppzBs.PpzBusinessAreaBusiness.BusinessAreaUpdate(ctx, req)
}

func (c *PpzBusinessAreaController) ActionBusinessAreaDelete(ctx context.Context, req *ppzCs.BusinessAreaDeleteRequest) (*ppzCs.BusinessAreaDeleteResponse, error) {
	return ppzBs.PpzBusinessAreaBusiness.BusinessAreaDelete(ctx, req)
}

func (c *PpzBusinessAreaController) ActionBusinessAreaUpdateStatus(ctx context.Context, req *ppzCs.BusinessAreaStatusRequest) (*ppzCs.BusinessAreaStatusResponse, error) {
	return ppzBs.PpzBusinessAreaBusiness.BusinessAreaUpdateStatus(ctx, req)
}
