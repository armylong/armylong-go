package feishu

import (
	"context"

	libraryFeishu "github.com/armylong/go-library/service/feishu"
)

type fsConfigBusiness struct{}

var FsConfigBusiness = &fsConfigBusiness{}

func (b *fsConfigBusiness) GetConfig(ctx context.Context, uid int64) (appId string, appSecretMasked string) {
	fsConfig := libraryFeishu.GetFsConfigByUid(uid)
	if fsConfig == nil {
		return "", ""
	}
	return fsConfig.AppId, fsConfig.AppSecret
}

func (b *fsConfigBusiness) SaveConfig(ctx context.Context, uid int64, appId, appSecret string) error {
	return libraryFeishu.SetFsConfigByUid(uid, appId, appSecret)
}

func (b *fsConfigBusiness) DeleteConfig(ctx context.Context, uid int64) error {
	return libraryFeishu.DeleteFsConfigByUid(uid)
}

func (b *fsConfigBusiness) ValidateConfig(ctx context.Context, uid int64) (bool, string) {
	return libraryFeishu.ValidateAppConfig(&libraryFeishu.GetTenantAccessTokenRequest{UID: uid})
}

func (b *fsConfigBusiness) HasUserAccessToken(ctx context.Context, uid int64) bool {
	token := libraryFeishu.GetUserAccessToken(&libraryFeishu.GetUserAccessTokenRequest{UID: uid})
	return token != ""
}
