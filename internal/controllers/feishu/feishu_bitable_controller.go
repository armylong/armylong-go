package feishu

import (
	"context"
	"errors"

	feishuBiz "github.com/armylong/armylong-go/internal/business/feishu"
	feishuCs "github.com/armylong/armylong-go/internal/cs/feishu"
)

// FeishuBitableController 飞书多维表格远程操作
// 通过通用代理模式，前端传action+参数，后端分发到飞书SDK并透传响应
type FeishuBitableController struct{}

// 通用代理入口
// 前端通过action指定操作类型，path_params/query/body传参
// business层根据action分发到对应的飞书SDK方法，响应原始JSON透传
func (c *FeishuBitableController) ActionFeishuProxy(ctx context.Context, req *feishuCs.BitableProxyRequest) (*feishuCs.BitableProxyResponse, error) {
	if req.Action == "" {
		return nil, errors.New("action不能为空")
	}
	return feishuBiz.Business.ProxyFeishu(ctx, req)
}
