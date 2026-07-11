package long_cli

import (
	longcliConfig "github.com/armylong/armylong-go/internal/common/config/long_cli"
	"github.com/gin-gonic/gin"
)

// LongCliController 龙的cli远程命令执行
type LongCliController struct{}

// ActionGetAgentServer 查询Agent状态
func (c *LongCliController) ActionGetAgentServer(ctx *gin.Context) (*map[string]string, error) {

	ret := map[string]string{
		"server":    ctx.Request.Host,
		"cdn":       longcliConfig.LongCliCDNBaseURL,
		"bootstrap": longcliConfig.BootstrapURL(),
	}
	return &ret, nil
}
