package github

import (
	githubBiz "github.com/armylong/armylong-go/internal/business/github"
	githubCs "github.com/armylong/armylong-go/internal/cs/github"
	"github.com/armylong/armylong-go/internal/middlewares"
	libraryGithub "github.com/armylong/go-library/service/github"
	"github.com/gin-gonic/gin"
)

// GithubConfigController GitHub应用配置与授权管理
type GithubConfigController struct{}

// 获取GitHub配置
func (c *GithubConfigController) ActionGetConfig(ctx *gin.Context) (*githubCs.GetConfigResponse, error) {
	return buildGithubConfigResponse(ctx), nil
}

// 保存GitHub应用配置
func (c *GithubConfigController) ActionSaveConfig(ctx *gin.Context, req *githubCs.SaveConfigRequest) (*githubCs.GetConfigResponse, error) {
	err := githubBiz.GhConfigBusiness.SaveConfig(ctx, middlewares.GetLoginUID(ctx), req.ClientID, req.ClientSecret)
	if err != nil {
		return nil, err
	}

	return buildGithubConfigResponse(ctx), nil
}

// 删除GitHub应用配置
func (c *GithubConfigController) ActionDeleteConfig(ctx *gin.Context) error {
	return githubBiz.GhConfigBusiness.DeleteConfig(ctx, middlewares.GetLoginUID(ctx))
}

// 处理GitHub授权回调
func (c *GithubConfigController) ActionCallback(ctx *gin.Context, req *libraryGithub.GetUserAccessTokenRequest) (*githubCs.CallbackResponse, error) {
	if req.Code == "" {
		return nil, githubCs.ErrCodeEmpty
	}

	if req.RedirectURI == "" {
		return nil, githubCs.ErrRedirectURIEmpty
	}

	req.UID = middlewares.GetLoginUID(ctx)

	token := libraryGithub.GetUserAccessToken(req)
	if token == "" {
		return nil, githubCs.ErrTokenEmpty
	}

	return &githubCs.CallbackResponse{Message: "授权成功"}, nil
}

// 构建统一的GitHub配置响应
func buildGithubConfigResponse(ctx *gin.Context) *githubCs.GetConfigResponse {
	uid := middlewares.GetLoginUID(ctx)

	clientId, clientSecretMasked := githubBiz.GhConfigBusiness.GetConfig(ctx, uid)

	isValid, validMsg := libraryGithub.ValidateAppConfig(uid)

	return &githubCs.GetConfigResponse{
		ClientID:           clientId,
		ClientSecretMasked: clientSecretMasked,
		IsValid:           isValid,
		ValidMsg:          validMsg,
		HasToken:          githubBiz.GhConfigBusiness.HasUserAccessToken(ctx, uid),
	}
}
