package longwork

import (
	"fmt"

	longWorkBiz "github.com/armylong/armylong-go/internal/business/long_work"
	"github.com/armylong/armylong-go/internal/middlewares"
	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
	"github.com/gin-gonic/gin"
)

type WorkController struct{}

func (c *WorkController) ActionWorkUser(ctx *gin.Context) (*longWorkModel.TbLongWorkUser, error) {
	uid := middlewares.GetLoginUID(ctx)
	if uid <= 0 {
		return nil, fmt.Errorf("用户id不能为空")
	}
	return longWorkBiz.UserBusiness.GetWorkUser(uid)
}

func (c *WorkController) ActionWorkList(ctx *gin.Context) ([]*longWorkModel.TbLongWork, error) {
	return longWorkBiz.WorkBusiness.GetWorkList(ctx)
}
