package init

import (
	"context"

	initBiz "github.com/armylong/armylong-go/internal/business/init"
	initCs "github.com/armylong/armylong-go/internal/cs/init"
	"github.com/armylong/armylong-go/internal/middlewares"
)

type InitController struct{}

func (c *InitController) ActionInit(ctx context.Context, req *initCs.InitRequest) (*initCs.InitResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	return initBiz.InitBusiness.Init(ctx, uid)
}
