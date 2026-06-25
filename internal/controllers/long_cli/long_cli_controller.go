package long_cli

import (
	"context"
	"fmt"

	"github.com/armylong/armylong-go/internal/common/config"
	longCliCs "github.com/armylong/armylong-go/internal/cs/long_cli"
	"github.com/armylong/armylong-go/internal/middlewares"
	ws "github.com/armylong/armylong-go/internal/websocket"
	libWs "github.com/armylong/go-library/service/websocket"
	"github.com/google/uuid"
)

// generateMsgId 生成唯一消息ID
func generateMsgId() string {
	return uuid.New().String()
}

// LongCliController 龙的cli远程命令执行
type LongCliController struct{}

// ActionSendCommand 下发命令给Agent
func (c *LongCliController) ActionSendCommand(ctx context.Context, req *longCliCs.SendCommandRequest) (*longCliCs.SendCommandResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)

	// 检查Agent是否在线
	agent := ws.GetAgent(uid)
	if agent == nil {
		return nil, fmt.Errorf("Agent不在线")
	}

	// 构造命令消息
	msgId := generateMsgId()
	commandData := map[string]any{
		"msg_id":  msgId,
		"command": req.Command,
		"args":    req.Args,
	}

	// 通过WS推送给Agent
	agentManager := ws.GetManager("long_cli_agent")
	if agentManager == nil {
		return nil, fmt.Errorf("Agent连接管理器未初始化")
	}
	wsMsg := libWs.NewMessage(config.WsTypeLongCliCommand, commandData)
	agentManager.PushToUsers([]int64{uid}, wsMsg)

	return &longCliCs.SendCommandResponse{MsgId: msgId}, nil
}

// ActionSendUpdate 通知Agent更新
func (c *LongCliController) ActionSendUpdate(ctx context.Context, req *longCliCs.SendUpdateRequest) (*longCliCs.SendUpdateResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)

	// 检查Agent是否在线
	agent := ws.GetAgent(uid)
	if agent == nil {
		return nil, fmt.Errorf("Agent不在线")
	}

	// 通过WS推送更新通知给Agent
	agentManager := ws.GetManager("long_cli_agent")
	if agentManager == nil {
		return nil, fmt.Errorf("Agent连接管理器未初始化")
	}
	wsMsg := libWs.NewMessage(config.WsTypeLongCliUpdate, nil)
	agentManager.PushToUsers([]int64{uid}, wsMsg)

	// 推送 long_cli_status(updating) 给前端
	webManager := ws.GetManager("long_cli_web")
	if webManager != nil {
		statusData := map[string]any{
			"status": "updating",
		}
		statusMsg := libWs.NewMessage(config.WsTypeLongCliStatus, statusData)
		webManager.PushToUsers([]int64{uid}, statusMsg)
	}

	return &longCliCs.SendUpdateResponse{}, nil
}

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
