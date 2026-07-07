package websocket

import (
	"net/http"

	"github.com/armylong/armylong-go/internal/middlewares"
	websocketcore "github.com/armylong/armylong-go/internal/websocket_core"
	libWs "github.com/armylong/go-library/service/websocket"
	"github.com/gin-gonic/gin"
)

// Init 初始化WebSocket连接管理器，应在服务启动时调用
func Init() {
	websocketcore.Register(websocketcore.ConnDefault, &groupResolver{})             // 全局WebSocket连接管理器
	websocketcore.Register(websocketcore.ConnLongChat, &longChatGroupResolver{})    // 龙聊连接管理器 群组查询走 tb_long_chat_member
	websocketcore.Register(websocketcore.ConnLongCliWeb, &longCliGroupResolver{})   // 龙cli连接管理器-前端
	websocketcore.Register(websocketcore.ConnLongCliAgent, &longCliGroupResolver{}) // 龙cli连接管理器-Agent端
}

// groupResolver 群组关系解析器，实现 GroupResolver 接口
type groupResolver struct{}

// GetGroups 查询用户参与的所有聊天ID（单聊+群聊），统一走 PushToGroup 频道推送
func (r *groupResolver) GetGroups(uid int64) []string {
	return nil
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
	manager := websocketcore.GetManager(websocketcore.ConnDefault)
	if manager == nil {
		return
	}
	client := manager.AddConn(userInfo.Uid, conn)
	defer func() {
		// RemoveConn 自动清理群组关系
		manager.RemoveConn(userInfo.Uid, client)
		_ = client.Close()
	}()

	// 读取循环：保持连接，检测断开
	for {
		msg := manager.ReadMessage(conn)
		if msg == nil {
			break
		}
	}
}
