package feishu

import (
	"context"

	feishuBiz "github.com/armylong/armylong-go/internal/business/feishu"
	feishuCs "github.com/armylong/armylong-go/internal/cs/feishu"
)

// FeishuBitableConfigController 飞书多维表格本地配置管理
type FeishuBitableConfigController struct{}

// 表格配置列表
func (c *FeishuBitableConfigController) ActionList(ctx context.Context, req *feishuCs.BitableConfigListRequest) (*feishuCs.BitableConfigListResponse, error) {
	return feishuBiz.FsBitableConfigBusiness.List(ctx, req)
}

// 获取表格配置详情
func (c *FeishuBitableConfigController) ActionGet(ctx context.Context, req *feishuCs.BitableConfigGetRequest) (*feishuCs.BitableConfigGetResponse, error) {
	return feishuBiz.FsBitableConfigBusiness.Get(ctx, req)
}

// 创建表格配置
func (c *FeishuBitableConfigController) ActionCreate(ctx context.Context, req *feishuCs.BitableConfigCreateRequest) (*feishuCs.BitableConfigCreateResponse, error) {
	return feishuBiz.FsBitableConfigBusiness.Create(ctx, req)
}

// 更新表格配置
func (c *FeishuBitableConfigController) ActionUpdate(ctx context.Context, req *feishuCs.BitableConfigUpdateRequest) (*feishuCs.BitableConfigUpdateResponse, error) {
	return feishuBiz.FsBitableConfigBusiness.Update(ctx, req)
}

// 删除表格配置
func (c *FeishuBitableConfigController) ActionDelete(ctx context.Context, req *feishuCs.BitableConfigDeleteRequest) (*feishuCs.BitableConfigDeleteResponse, error) {
	return feishuBiz.FsBitableConfigBusiness.Delete(ctx, req)
}
