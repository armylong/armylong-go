package feishu

import (
	"context"
	"os"

	feishuBiz "github.com/armylong/armylong-go/internal/business/feishu"
	feishuCs "github.com/armylong/armylong-go/internal/cs/feishu"
	libraryFeishu "github.com/armylong/go-library/service/feishu"
)

// FeishuConfigController 飞书应用配置与授权管理
type FeishuConfigController struct{}

// 获取飞书配置
func (c *FeishuConfigController) ActionGetConfig(ctx context.Context) (*feishuCs.GetConfigResponse, error) {
	return buildConfigResponse(), nil
}

// 保存飞书应用配置
func (c *FeishuConfigController) ActionSaveConfig(ctx context.Context, req *feishuCs.SaveConfigRequest) (*feishuCs.GetConfigResponse, error) {
	err := feishuBiz.FsConfigBusiness.SaveConfig(req.AppId, req.AppSecret)
	if err != nil {
		return nil, err
	}

	return buildConfigResponse(), nil
}

// 删除飞书应用配置
func (c *FeishuConfigController) ActionDeleteConfig(ctx context.Context) error {
	return feishuBiz.FsConfigBusiness.DeleteConfig()
}

// 处理飞书授权回调
func (c *FeishuConfigController) ActionCallback(ctx context.Context, req *libraryFeishu.GetUserAccessTokenRequest) (*feishuCs.CallbackResponse, error) {
	if req.Code == "" {
		return nil, feishuCs.ErrCodeEmpty
	}
	if req.RedirectURI == "" {
		req.RedirectURI = libraryFeishu.RedirectURI
	}

	appId := os.Getenv(libraryFeishu.EnvAppId)
	appSecret := os.Getenv(libraryFeishu.EnvAppSecret)
	if appId == "" || appSecret == "" {
		return nil, feishuCs.ErrConfigEmpty
	}

	token := libraryFeishu.GetUserAccessToken(req)
	if token == "" {
		return nil, feishuCs.ErrTokenEmpty
	}

	return &feishuCs.CallbackResponse{Message: "授权成功"}, nil
}

// 构建统一的飞书配置响应
func buildConfigResponse() *feishuCs.GetConfigResponse {
	appId, appSecretMasked := feishuBiz.FsConfigBusiness.GetConfig()

	isValid := false
	validMsg := "未配置"
	if appId != "" {
		isValid, validMsg = feishuBiz.FsConfigBusiness.ValidateConfig()
	}

	return &feishuCs.GetConfigResponse{
		AppId:           appId,
		AppSecretMasked: appSecretMasked,
		IsValid:         isValid,
		ValidMsg:        validMsg,
		HasToken:        feishuBiz.FsConfigBusiness.HasUserAccessToken(),
	}
}
