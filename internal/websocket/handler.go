package websocket

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/armylong/armylong-go/internal/common/webcache"
	"github.com/armylong/armylong-go/internal/middlewares"
	libWs "github.com/armylong/go-library/service/websocket"
	"github.com/gin-gonic/gin"
)

const (
	ConnDefault      = "default"
	ConnLongChat     = "long_chat"
	ConnLongCliWeb   = "long_cli_web"
	ConnLongCliAgent = "long_cli_agent"
)

// groupResolver 群组关系解析器，实现 GroupResolver 接口
type groupResolver struct{}

// GetGroups 查询用户参与的所有聊天ID（单聊+群聊），统一走 PushToGroup 频道推送
func (r *groupResolver) GetGroups(uid int64) []string {
	return nil
}

// managers 按业务名注册的连接管理器
var managers = map[string]*libWs.ConnManager{}

// Register 注册一个业务的连接管理器
func Register(name string, resolver libWs.GroupResolver) {
	var channel = "armylong:ws"
	if name != "" && name != ConnDefault {
		channel = fmt.Sprintf("%s:%s", channel, name)
	}
	m := libWs.NewConnManager(webcache.RedisClient.Client, channel, resolver)
	m.SetName(name)
	m.Subscribe(context.Background())
	managers[name] = m
}

// GetManager 获取指定业务的连接管理器
func GetManager(name string) *libWs.ConnManager {
	return managers[name]
}

// Init 初始化WebSocket连接管理器，应在服务启动时调用
func Init() {
	Register(ConnDefault, &groupResolver{})             // 全局WebSocket连接管理器
	Register(ConnLongChat, &longChatGroupResolver{})    // 龙聊连接管理器 群组查询走 tb_long_chat_member
	Register(ConnLongCliWeb, &longCliGroupResolver{})   // 龙cli连接管理器-前端
	Register(ConnLongCliAgent, &longCliGroupResolver{}) // 龙cli连接管理器-Agent端
}

// HandleWebSocket 处理WebSocket连接请求
// 鉴权方式：通过query参数 ?token=xxx 传入登录token
// 浏览器WebSocket API不支持自定义Header，只能通过URL参数传递
func HandleWebSocket(ctx *gin.Context) {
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
	manager := GetManager(ConnDefault)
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
