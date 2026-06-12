package feishu

import (
	feishuBiz "github.com/armylong/armylong-go/internal/business/feishu"
	feishuCs "github.com/armylong/armylong-go/internal/cs/feishu"
	"github.com/gin-gonic/gin"
)

// FeishuController 飞书通用API代理
// 前端传api_path+http_method+参数，后端纯HTTP透传到飞书开放平台
type FeishuController struct{}

// 通用代理入口
// 前端传api_path、http_method、query、body等参数，后端直接发起HTTP请求透传
// 用ctx.Data直接写原始JSON字节，ctx.Abort()阻止框架再包装一层
func (c *FeishuController) ActionFeishuProxy(ctx *gin.Context, req *feishuCs.FeishuProxyRequest) {
	if req.ApiPath == "" {
		ctx.JSON(500, gin.H{"code": -1, "msg": "api_path不能为空"})
		ctx.Abort()
		return
	}
	feishuResp, err := feishuBiz.FeishuProxyBusiness.ProxyFeishu(ctx, req)
	if err != nil {
		ctx.JSON(500, gin.H{"code": -1, "msg": err.Error()})
		ctx.Abort()
		return
	}
	// 直接写原始JSON字节，不经过框架的Success包装
	ctx.Data(200, "application/json; charset=utf-8", *feishuResp)
	ctx.Abort()
}
