package long_doc

import (
	"context"

	longDocBiz "github.com/armylong/armylong-go/internal/business/long_doc"
	"github.com/armylong/armylong-go/internal/middlewares"
	longDocCs "github.com/armylong/armylong-go/internal/cs/long_doc"
)

type LongDocController struct{}

func (c *LongDocController) ActionList(ctx context.Context, req *longDocCs.DocListRequest) (*longDocCs.DocListResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	if uid == 0 {
		return nil, nil
	}
	return longDocBiz.LongDocBusiness.GetDocList(uid)
}

func (c *LongDocController) ActionCreate(ctx context.Context, req *longDocCs.CreateDocRequest) (*longDocCs.CreateDocResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	if uid == 0 {
		return nil, nil
	}
	return longDocBiz.LongDocBusiness.CreateDoc(uid, req)
}

func (c *LongDocController) ActionDelete(ctx context.Context, req *longDocCs.DeleteDocRequest) error {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	if uid == 0 {
		return nil
	}
	return longDocBiz.LongDocBusiness.DeleteDoc(uid, req)
}

func (c *LongDocController) ActionGet(ctx context.Context, req *longDocCs.GetDocRequest) (*longDocCs.GetDocResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	if uid == 0 {
		return nil, nil
	}
	return longDocBiz.LongDocBusiness.GetDoc(uid, req)
}

func (c *LongDocController) ActionSave(ctx context.Context, req *longDocCs.SaveDocRequest) error {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	if uid == 0 {
		return nil
	}
	return longDocBiz.LongDocBusiness.SaveDoc(uid, req)
}

func (c *LongDocController) ActionRename(ctx context.Context, req *longDocCs.RenameDocRequest) error {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	if uid == 0 {
		return nil
	}
	return longDocBiz.LongDocBusiness.RenameDoc(uid, req)
}

func (c *LongDocController) ActionMove(ctx context.Context, req *longDocCs.MoveDocRequest) error {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	if uid == 0 {
		return nil
	}
	return longDocBiz.LongDocBusiness.MoveDoc(uid, req)
}
