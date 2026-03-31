package feishu

import (
	"context"

	feishuBusiness "github.com/armylong/armylong-go/internal/business/feishu/cloud_doc"
	cloudDocCs "github.com/armylong/armylong-go/internal/cs/feishu/cloud_doc"
)

type FeishuCloudDocController struct{}

func (c *FeishuCloudDocController) ActionSearchBaseTables(ctx context.Context, req *cloudDocCs.SearchBaseTablesRequest) (*cloudDocCs.SearchBaseTablesUrlResponse, error) {
	return feishuBusiness.BaseTablesBusiness.SearchBaseTables(ctx, req)
}

func (c *FeishuCloudDocController) ActionUpdateBaseTables(ctx context.Context, req *cloudDocCs.UpdateBaseTablesRequest) (*cloudDocCs.UpdateBaseTablesUrlResponse, error) {
	return feishuBusiness.BaseTablesBusiness.UpdateBaseTables(ctx, req)
}
