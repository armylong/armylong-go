package github

import (
	githubBiz "github.com/armylong/armylong-go/internal/business/github"
	githubCs "github.com/armylong/armylong-go/internal/cs/github"
	"github.com/armylong/armylong-go/internal/middlewares"
	"github.com/gin-gonic/gin"
)

// GithubController GitHub通用API代理
// 前端传api_path+http_method+参数，后端纯HTTP透传到GitHub API
type GithubController struct{}

// 通用代理入口
// 前端传api_path、http_method、query、body等参数，后端直接发起HTTP请求透传
// 用ctx.Data直接写原始JSON字节，ctx.Abort()阻止框架再包装一层
func (c *GithubController) ActionGithubProxy(ctx *gin.Context, req *githubCs.GithubProxyRequest) {

	if req.ApiPath == "" {
		ctx.JSON(500, gin.H{"code": -1, "msg": "api_path不能为空"})
		ctx.Abort()
		return
	}
	githubResp, statusCode, err := githubBiz.GithubProxyBusiness.ProxyGithub(ctx, middlewares.GetLoginUID(ctx), req)
	if err != nil {
		ctx.JSON(500, gin.H{"code": -1, "msg": err.Error()})
		ctx.Abort()
		return
	}
	// 透传GitHub API的HTTP状态码和原始响应
	ctx.Data(statusCode, "application/json; charset=utf-8", *githubResp)
	ctx.Abort()
}
