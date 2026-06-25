package websocket

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/armylong/armylong-go/internal/common/config"
	"github.com/armylong/armylong-go/internal/middlewares"
	libWs "github.com/armylong/go-library/service/websocket"
	"github.com/gin-gonic/gin"
)

// groupResolver 群组关系解析器，实现 GroupResolver 接口
type longCliGroupResolver struct{}

// GetGroups 查询用户参与的所有聊天ID（单聊+群聊），统一走 PushToGroup 频道推送
func (r *longCliGroupResolver) GetGroups(uid int64) []string {
	return nil
}

// HandleWebSocket 处理WebSocket连接请求
// 鉴权方式：通过query参数 ?token=xxx 传入登录token
// 浏览器WebSocket API不支持自定义Header，只能通过URL参数传递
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

	fmt.Printf("ws connected: uid=%d\n", userInfo.Uid)

	// 读取循环：保持连接，检测断开
	// SetReadDeadline 实现被动心跳检测，60秒无消息则断开
	for {
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}

	fmt.Printf("ws disconnected: uid=%d\n", userInfo.Uid)
}

// LongCliHandleAgentWebSocket 处理Agent端WebSocket连接请求
// 鉴权方式：通过query参数 ?token=xxx 传入登录token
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

	fmt.Printf("[long_cli_agent] connected: uid=%d\n", userInfo.Uid)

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
		case config.WsTypeLongCliRegister:
			// Agent上线注册，上报系统信息+版本号
			fmt.Printf("[long_cli_agent] register from uid=%d, data=%s\n", userInfo.Uid, string(msg.Data))
			// TODO: 记录Agent信息，推送 long_cli_status 给前端

		case config.WsTypeLongCliOutput:
			// 命令执行实时输出，转发给前端
			fmt.Printf("[long_cli_agent] output from uid=%d\n", userInfo.Uid)
			webManager := GetManager("long_cli_web")
			if webManager != nil {
				wsMsg := libWs.NewMessage(config.WsTypeLongCliOutput, msg.Data)
				webManager.PushToUsers([]int64{userInfo.Uid}, wsMsg)
			}

		case config.WsTypeLongCliResult:
			// 命令执行结果，转发给前端
			fmt.Printf("[long_cli_agent] result from uid=%d\n", userInfo.Uid)
			webManager := GetManager("long_cli_web")
			if webManager != nil {
				wsMsg := libWs.NewMessage(config.WsTypeLongCliResult, msg.Data)
				webManager.PushToUsers([]int64{userInfo.Uid}, wsMsg)
			}

		default:
			fmt.Printf("[long_cli_agent] unknown type=%s from uid=%d\n", msg.Type, userInfo.Uid)
		}
	}

	fmt.Printf("[long_cli_agent] disconnected: uid=%d\n", userInfo.Uid)
}
