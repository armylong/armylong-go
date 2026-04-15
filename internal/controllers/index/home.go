package index

import (
	indexBusiness "github.com/armylong/armylong-go/internal/business/index"
	indexCs "github.com/armylong/armylong-go/internal/cs/index"
	"github.com/gin-gonic/gin"
)

type IndexController struct{}

func (c *IndexController) ActionDesktopOs(ctx *gin.Context, req *indexCs.DesktopOsRequest) (*indexCs.DesktopOsResponse, error) {
	return indexBusiness.HomeBusiness.DesktopOs(ctx, req)
}
