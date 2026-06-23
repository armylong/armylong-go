package github

import "encoding/json"

// GitHub代理-请求
// 前端传完整api_path，后端直接透传HTTP请求到GitHub API
type GithubProxyRequest struct {
	ApiPath    string            `json:"api_path" form:"api_path"`       // 完整API路径，如 /user/repos 或 /repos/{owner}/{repo}/contents/{path}
	HttpMethod string            `json:"http_method" form:"http_method"` // HTTP方法(GET/POST/PUT/PATCH/DELETE)
	Header     map[string]string `json:"header" form:"header"`           // 请求头(后端自动加Authorization)
	Query      map[string]string `json:"query" form:"query"`             // URL查询参数
	Body       json.RawMessage   `json:"body" form:"body"`               // 请求体(任意JSON，POST/PUT/PATCH时用)
}

// GitHub通用代理-响应（原始JSON字节）
type GithubProxyResponse = json.RawMessage
