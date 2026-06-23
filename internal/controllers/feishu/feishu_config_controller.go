package feishu

import (
	feishuBiz "github.com/armylong/armylong-go/internal/business/feishu"
	feishuCs "github.com/armylong/armylong-go/internal/cs/feishu"
	"github.com/armylong/armylong-go/internal/middlewares"
	libraryFeishu "github.com/armylong/go-library/service/feishu"
	"github.com/gin-gonic/gin"
)

// FeishuConfigController 飞书应用配置与授权管理
type FeishuConfigController struct{}

// 获取飞书配置
func (c *FeishuConfigController) ActionGetConfig(ctx *gin.Context) (*feishuCs.GetConfigResponse, error) {
	return buildConfigResponse(ctx), nil
}

// 保存飞书应用配置
func (c *FeishuConfigController) ActionSaveConfig(ctx *gin.Context, req *feishuCs.SaveConfigRequest) (*feishuCs.GetConfigResponse, error) {
	err := feishuBiz.FsConfigBusiness.SaveConfig(ctx, middlewares.GetLoginUID(ctx), req.AppId, req.AppSecret)
	if err != nil {
		return nil, err
	}

	return buildConfigResponse(ctx), nil
}

// 删除飞书应用配置
func (c *FeishuConfigController) ActionDeleteConfig(ctx *gin.Context) error {
	return feishuBiz.FsConfigBusiness.DeleteConfig(ctx, middlewares.GetLoginUID(ctx))
}

// 处理飞书授权回调
func (c *FeishuConfigController) ActionCallback(ctx *gin.Context, req *libraryFeishu.GetUserAccessTokenRequest) (*feishuCs.CallbackResponse, error) {
	if req.Code == "" {
		return nil, feishuCs.ErrCodeEmpty
	}
	if req.RedirectURI == "" {
		req.RedirectURI = libraryFeishu.RedirectURI
	}

	req.UID = middlewares.GetLoginUID(ctx)

	token := libraryFeishu.GetUserAccessToken(req)
	if token == "" {
		return nil, feishuCs.ErrTokenEmpty
	}

	return &feishuCs.CallbackResponse{Message: "授权成功"}, nil
}

// 构建统一的飞书配置响应
func buildConfigResponse(ctx *gin.Context) *feishuCs.GetConfigResponse {
	uid := middlewares.GetLoginUID(ctx)

	appId, appSecretMasked := feishuBiz.FsConfigBusiness.GetConfig(ctx, uid)

	isValid, validMsg := libraryFeishu.ValidateAppConfig(&libraryFeishu.GetTenantAccessTokenRequest{
		UID: uid,
	})

	return &feishuCs.GetConfigResponse{
		AppId:           appId,
		AppSecretMasked: appSecretMasked,
		IsValid:         isValid,
		ValidMsg:        validMsg,
		HasToken:        feishuBiz.FsConfigBusiness.HasUserAccessToken(ctx, uid),
	}
}
