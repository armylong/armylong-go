package longwork

import (
	longWorkBiz "github.com/armylong/armylong-go/internal/business/long_work"
	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
	"github.com/gin-gonic/gin"
)

type WorkController struct{}

func (c *WorkController) ActionWorkList(ctx *gin.Context) ([]*longWorkModel.TbLongWork, error) {
	return longWorkBiz.WorkBusiness.GetWorkList(ctx)
}
