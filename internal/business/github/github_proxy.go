package github

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	githubCs "github.com/armylong/armylong-go/internal/cs/github"
	libraryGithub "github.com/armylong/go-library/service/github"
	"github.com/armylong/go-library/service/httpx"
)

type githubProxyBusiness struct{}

var GithubProxyBusiness = &githubProxyBusiness{}

// GitHub API基础URL
const githubBaseUrl = "https://api.github.com"

// GitHub通用代理
// 前端传api_path+http_method+参数，后端直接发起HTTP请求透传到GitHub API
// 不依赖go-github SDK，纯HTTP透传
func (b *githubProxyBusiness) ProxyGithub(ctx context.Context, uid int64, req *githubCs.GithubProxyRequest) (*githubCs.GithubProxyResponse, int, error) {

	// 构造完整URL
	fullUrl := githubBaseUrl + req.ApiPath
	if len(req.Query) > 0 {
		params := url.Values{}
		for k, v := range req.Query {
			params.Set(k, v)
		}
		fullUrl = fullUrl + "?" + params.Encode()
	}

	// 构造请求头
	headers := map[string]string{
		"Authorization": libraryGithub.GetUserAccessTokenHeader(&libraryGithub.GetUserAccessTokenRequest{UID: uid}),
		"Content-Type":  "application/json; charset=utf-8",
		"Accept":        "application/vnd.github.v3+json",
	}
	// 合并自定义header
	for k, v := range req.Header {
		headers[k] = v
	}

	// POST/PUT/PATCH时，如果body为空，默认补{}
	method := strings.ToUpper(req.HttpMethod)
	body := req.Body
	if (method == http.MethodPost || method == http.MethodPut) && len(body) == 0 {
		body = []byte("{}")
	}

	// 根据http_method调不同的httpx方法
	var resp *httpx.Response
	var err error
	switch method {
	case http.MethodGet:
		resp, err = httpx.GetWithHeader(fullUrl, headers)
	case http.MethodPost:
		resp, err = httpx.PostWithHeader(fullUrl, body, headers)
	case http.MethodPut:
		resp, err = httpx.PutWithHeader(fullUrl, body, headers)
	case http.MethodDelete:
		resp, err = httpx.DeleteWithHeader(fullUrl, headers)
	default:
		return nil, 0, fmt.Errorf("不支持的HTTP方法: %s", req.HttpMethod)
	}

	if err != nil {
		return nil, 0, fmt.Errorf("GitHub API请求失败: %w", err)
	}

	// 透传原始响应和状态码
	raw := githubCs.GithubProxyResponse(resp.Data)
	return &raw, resp.StatusCode, nil
}
