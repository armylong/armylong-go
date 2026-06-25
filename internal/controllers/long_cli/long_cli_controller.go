package long_cli

import (
	"context"

	longCliCs "github.com/armylong/armylong-go/internal/cs/long_cli"
	"github.com/armylong/armylong-go/internal/middlewares"
	ws "github.com/armylong/armylong-go/internal/websocket"
)

// LongCliController 龙的cli远程命令执行
type LongCliController struct{}

// ActionGetAgentStatus 查询Agent状态
func (c *LongCliController) ActionGetAgentStatus(ctx context.Context, req *longCliCs.GetAgentStatusRequest) (*longCliCs.GetAgentStatusResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)

	agent := ws.GetAgent(uid)
	if agent == nil {
		return &longCliCs.GetAgentStatusResponse{Online: false}, nil
	}

	return &longCliCs.GetAgentStatusResponse{
		Online:  true,
		Os:      agent.Os,
		Arch:    agent.Arch,
		Version: agent.Version,
	}, nil
}
