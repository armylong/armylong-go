package github

import (
	"context"

	libraryGithub "github.com/armylong/go-library/service/github"
)

type ghConfigBusiness struct{}

var GhConfigBusiness = &ghConfigBusiness{}

// 获取GitHub配置
func (b *ghConfigBusiness) GetConfig(ctx context.Context, uid int64) (clientId string, clientSecretMasked string) {
	ghConfig := libraryGithub.GetGhConfigByUid(uid)
	if ghConfig == nil {
		return "", ""
	}
	return ghConfig.ClientID, ghConfig.ClientSecret
}

// 保存GitHub应用配置
func (b *ghConfigBusiness) SaveConfig(ctx context.Context, uid int64, clientId, clientSecret string) error {
	return libraryGithub.SetGhConfigByUid(uid, clientId, clientSecret)
}

// 删除GitHub应用配置
func (b *ghConfigBusiness) DeleteConfig(ctx context.Context, uid int64) error {
	return libraryGithub.DeleteGhConfigByUid(uid)
}

// 验证应用配置是否有效
func (b *ghConfigBusiness) ValidateConfig(ctx context.Context, uid int64) (bool, string) {
	return libraryGithub.ValidateAppConfig(uid)
}

// 是否有用户AccessToken
func (b *ghConfigBusiness) HasUserAccessToken(ctx context.Context, uid int64) bool {
	token := libraryGithub.GetUserAccessToken(&libraryGithub.GetUserAccessTokenRequest{UID: uid})
	return token != ""
}
