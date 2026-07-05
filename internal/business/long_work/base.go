package long_work

import (
	"context"

	longWorkCs "github.com/armylong/armylong-go/internal/cs/long_work"
	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
	websocketregistry "github.com/armylong/armylong-go/internal/websocket_registry"
	libraryFeishu "github.com/armylong/go-library/service/feishu"
	libraryGithub "github.com/armylong/go-library/service/github"
)

type baseBusiness struct{}

var BaseBusiness = &baseBusiness{}

const (
	ConfiguredIgnore = 0 // 无需配置
	ConfiguredYes    = 1 // 已配置
	ConfiguredNo     = 2 // 未配置
)

// 校验用户配置是否满足
func (b *baseBusiness) GetUserAccess(ctx context.Context, uid, workId int64) (ret longWorkCs.GetUserAccessResponse, err error) {

	workUser, err := UserBusiness.GetWorkUser(ctx, uid)
	if err != nil {
		return ret, err
	}

	ret.Configured = ConfiguredYes

	// long-cli是所有地方都需要校验的配置
	agentInfo := websocketregistry.GetAgent(uid)
	if agentInfo == nil {
		ret.Configured = ConfiguredNo
		ret.LongCliConfigured = ConfiguredNo
	} else {
		ret.LongCliConfigured = ConfiguredYes
	}

	// 如果是白名单账号, 需要自己配置飞书授权
	if workUser.Uid == workUser.TokenUid {
		isValid, _ := libraryFeishu.ValidateAppConfig(&libraryFeishu.GetTenantAccessTokenRequest{
			UID: uid,
		})
		if !isValid {
			ret.Configured = ConfiguredNo
			ret.FeishuConfigured = ConfiguredNo
		} else {
			ret.FeishuConfigured = ConfiguredYes
		}
	}

	// 个别工作下需要配置的东西是不同的
	if workId > 0 {
		work, err := longWorkModel.TbLongWorkModel.GetByWorkId(ctx, workId)
		if err != nil {
			return ret, err
		}
		// 工作需要的权限配置校验
		if work.NeedAccess != nil {
			for _, need := range *work.NeedAccess {
				if need == "github" {
					isValid, _ := libraryGithub.ValidateAppConfig(uid)
					if !isValid {
						ret.Configured = ConfiguredNo
						ret.GithubConfigured = ConfiguredNo
					} else {
						ret.GithubConfigured = ConfiguredYes
					}
				}
			}
		}
	}

	return ret, err
}
