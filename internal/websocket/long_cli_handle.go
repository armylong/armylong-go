package websocket

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/armylong/armylong-go/internal/common/config"
	"github.com/armylong/armylong-go/internal/middlewares"
	libWs "github.com/armylong/go-library/service/websocket"
	"github.com/gin-gonic/gin"
)

// AgentInfo 记录在线Agent的信息
type AgentInfo struct {
	Os      string `json:"os"`
	Arch    string `json:"arch"`
	Version string `json:"version"`
}

// agentRegistry 在线Agent注册表，uid -> AgentInfo
var agentRegistry = map[int64]*AgentInfo{}
var agentRegistryLock sync.RWMutex

// SetAgent 记录Agent信息
func SetAgent(uid int64, info *AgentInfo) {
	agentRegistryLock.Lock()
	defer agentRegistryLock.Unlock()
	agentRegistry[uid] = info
}

// GetAgent 查询Agent信息
func GetAgent(uid int64) *AgentInfo {
	agentRegistryLock.RLock()
	defer agentRegistryLock.RUnlock()
	return agentRegistry[uid]
}

// RemoveAgent 移除Agent信息
func RemoveAgent(uid int64) {
	agentRegistryLock.Lock()
	defer agentRegistryLock.Unlock()
	delete(agentRegistry, uid)
}

// groupResolver 群组关系解析器，实现 GroupResolver 接口
type longCliGroupResolver struct{}

// GetGroups 查询用户参与的所有聊天ID（单聊+群聊），统一走 PushToGroup 频道推送
func (r *longCliGroupResolver) GetGroups(uid int64) []string {
	return nil
}

// LongCliHandleWebSocket 处理前端WebSocket连接请求
// 鉴权方式：通过query参数 ?token=xxx 传入登录token
// 前端WS既收又发：收Agent输出/状态，发终端按键输入
func LongCliHandleWebSocket(ctx *gin.Context) {
	token := ctx.Query("token")
	if token == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"message": "缺少token"})
		return
	}

	userInfo, err := middlewares.LoadUserByToken(token)
	if err != nil || userInfo == nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"message": "token无效或已过期"})
		return
	}

	conn, err := libWs.Upgrade(ctx)
	if err != nil {
		return
	}

	// AddConn 自动调用 resolver.GetGroups(uid) 加入群组
	manager := GetManager("long_cli_web")
	if manager == nil {
		return
	}
	client := manager.AddConn(userInfo.Uid, conn)
	defer func() {
		// RemoveConn 自动清理群组关系
		manager.RemoveConn(userInfo.Uid, client)
		_ = client.Close()
	}()

	fmt.Printf("[long_cli_web] connected: uid=%d\n", userInfo.Uid)

	// 读取循环：解析前端消息，按type路由
	for {
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		_, msgBytes, err := conn.ReadMessage()
		if err != nil {
			break
		}

		var msg struct {
			Type string          `json:"type"`
			Data json.RawMessage `json:"data"`
		}
		if json.Unmarshal(msgBytes, &msg) != nil {
			continue
		}

		switch msg.Type {
		case config.WsTypeLongCliWebInput:
			// 前端终端按键输入，转发给Agent
			agentManager := GetManager("long_cli_agent")
			if agentManager != nil {
				// 转发时改用 long_cli_shell_input 类型
				wsMsg := libWs.NewMessage(config.WsTypeLongCliShellInput, msg.Data)
				agentManager.PushToUsers([]int64{userInfo.Uid}, wsMsg)
			}

		case "long_cli_web_resize":
			// 前端终端窗口大小变更，转发给Agent
			agentManager := GetManager("long_cli_agent")
			if agentManager != nil {
				wsMsg := libWs.NewMessage(config.WsTypeLongCliResize, msg.Data)
				agentManager.PushToUsers([]int64{userInfo.Uid}, wsMsg)
			}

		case "ping":
			// 心跳，忽略

		default:
			fmt.Printf("[long_cli_web] unknown type=%s from uid=%d\n", msg.Type, userInfo.Uid)
		}
	}

	fmt.Printf("[long_cli_web] disconnected: uid=%d\n", userInfo.Uid)
}

// LongCliHandleAgentWebSocket 处理Agent端WebSocket连接请求
// 鉴权方式：通过query参数 ?token=xxx 传入登录token
// 连接即注册：os/arch/version 通过query参数传入，连接成功自动注册并通知前端
func LongCliHandleAgentWebSocket(ctx *gin.Context) {
	token := ctx.Query("token")
	if token == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"message": "缺少token"})
		return
	}

	userInfo, err := middlewares.LoadUserByToken(token)
	if err != nil || userInfo == nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"message": "token无效或已过期"})
		return
	}

	conn, err := libWs.Upgrade(ctx)
	if err != nil {
		return
	}

	// 从query参数读取Agent信息，连接即注册
	agentInfo := &AgentInfo{
		Os:      ctx.Query("os"),
		Arch:    ctx.Query("arch"),
		Version: ctx.Query("version"),
	}
	SetAgent(userInfo.Uid, agentInfo)
	fmt.Printf("[long_cli_agent] connected: uid=%d, os=%s, arch=%s, version=%s\n", userInfo.Uid, agentInfo.Os, agentInfo.Arch, agentInfo.Version)

	// 推送 long_cli_status(online) 给前端
	webManager := GetManager("long_cli_web")
	if webManager != nil {
		statusData := map[string]any{
			"status":  "online",
			"os":      agentInfo.Os,
			"arch":    agentInfo.Arch,
			"version": agentInfo.Version,
		}
		wsMsg := libWs.NewMessage(config.WsTypeLongCliStatus, statusData)
		webManager.PushToUsers([]int64{userInfo.Uid}, wsMsg)
	}

	// AddConn 自动调用 resolver.GetGroups(uid) 加入群组
	manager := GetManager("long_cli_agent")
	if manager == nil {
		return
	}
	client := manager.AddConn(userInfo.Uid, conn)
	defer func() {
		// RemoveConn 自动清理群组关系
		manager.RemoveConn(userInfo.Uid, client)
		_ = client.Close()
	}()

	// 连接即注册后，自动对比版本，落后则推更新（必须在AddConn之后，否则消息推不出去）
	if agentInfo.Version != "" && agentInfo.Version != config.LongCliLatestVersion() {
		fmt.Printf("[long_cli_agent] 版本落后: agent=%s, latest=%s, 推送更新\n", agentInfo.Version, config.LongCliLatestVersion())
		wsMsg := libWs.NewMessage(config.WsTypeLongCliUpdate, nil)
		manager.PushToUsers([]int64{userInfo.Uid}, wsMsg)

		// 推送 updating 状态给前端
		if webManager != nil {
			statusData := map[string]any{
				"status": "updating",
			}
			statusMsg := libWs.NewMessage(config.WsTypeLongCliStatus, statusData)
			webManager.PushToUsers([]int64{userInfo.Uid}, statusMsg)
		}
	}

	// 读取循环：解析消息，按 type 路由
	for {
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		_, msgBytes, err := conn.ReadMessage()
		if err != nil {
			break
		}

		// 解析消息 type 字段
		var msg struct {
			Type string          `json:"type"`
			Data json.RawMessage `json:"data"`
		}
		if json.Unmarshal(msgBytes, &msg) != nil {
			fmt.Printf("[long_cli_agent] invalid message from uid=%d\n", userInfo.Uid)
			continue
		}

		// 按 type 路由
		switch msg.Type {
		case config.WsTypeLongCliOutput:
			// 终端原始输出，转发给前端
			webManager := GetManager("long_cli_web")
			if webManager != nil {
				wsMsg := libWs.NewMessage(config.WsTypeLongCliOutput, msg.Data)
				webManager.PushToUsers([]int64{userInfo.Uid}, wsMsg)
			}

		case config.WsTypeLongCliResult:
			// 一次性命令执行结果，转发给前端
			webManager := GetManager("long_cli_web")
			if webManager != nil {
				wsMsg := libWs.NewMessage(config.WsTypeLongCliResult, msg.Data)
				webManager.PushToUsers([]int64{userInfo.Uid}, wsMsg)
			}

		case "ping":
			// Agent心跳，忽略即可（收到消息后SetReadDeadline已在循环顶部重置）

		default:
			fmt.Printf("[long_cli_agent] unknown type=%s from uid=%d\n", msg.Type, userInfo.Uid)
		}
	}

	fmt.Printf("[long_cli_agent] disconnected: uid=%d\n", userInfo.Uid)

	// Agent断线，移除注册信息，推送 long_cli_status(offline) 给前端
	RemoveAgent(userInfo.Uid)
	webManager = GetManager("long_cli_web")
	if webManager != nil {
		statusData := map[string]any{
			"status": "offline",
		}
		wsMsg := libWs.NewMessage(config.WsTypeLongCliStatus, statusData)
		webManager.PushToUsers([]int64{userInfo.Uid}, wsMsg)
	}
}
