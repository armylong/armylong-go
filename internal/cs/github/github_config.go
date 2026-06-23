package github

import "errors"

// 保存GitHub应用配置-请求
type SaveConfigRequest struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

// 获取GitHub配置-响应
type GetConfigResponse struct {
	ClientID           string `json:"client_id"`
	ClientSecretMasked string `json:"client_secret_masked"`
	IsValid            bool   `json:"is_valid"`
	ValidMsg           string `json:"valid_msg"`
	HasToken           bool   `json:"has_token"`
}

// 授权回调-响应
type CallbackResponse struct {
	Message string `json:"message"`
}

var (
	ErrCodeEmpty        = errors.New("缺少code参数")
	ErrRedirectURIEmpty = errors.New("缺少redirect_uri参数")
	ErrConfigEmpty      = errors.New("未配置GitHub应用，请先配置Client ID和Client Secret")
	ErrTokenEmpty       = errors.New("access_token为空")
)
