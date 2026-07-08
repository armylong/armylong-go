package websocket

import (
	"fmt"
	"sync"

	wsconfig "github.com/armylong/armylong-go/internal/common/config/ws_config"
	"github.com/armylong/armylong-go/internal/middlewares"
	websocketcore "github.com/armylong/armylong-go/internal/websocket_core"
	libWs "github.com/armylong/go-library/service/websocket"
	"github.com/gin-gonic/gin"
)

// agentUpdatePushedMD5 记录每个uid上次推送更新时的MD5，同一个MD5不重复推送
var agentUpdatePushedMD5 = map[int64]string{}
var agentUpdatePushedMD5Lock sync.RWMutex

type LongCliServer struct {
	Uid int64
}

func (s *LongCliServer) BusinessRouter(ctx *gin.Context, msg *libWs.ReceiveMessage) {
	// 启动服务端
	// 发给服务端的消息（如心跳）
	switch msg.Type {
	case libWs.WsTypePing:
		// 心跳，忽略
		if msg.From == wsconfig.MsgRoleAgent {
			s.checkAgentUpdate(ctx)
		}
	}
}

// 检查token
func (s *LongCliServer) Init(ctx *gin.Context) error {
	s.Uid = middlewares.GetLoginUIDByToken(ctx.Query("token"))
	if s.Uid <= 0 {
		return fmt.Errorf("token无效或已过期")
	}
	return nil
}

// 下线清理
func (s *LongCliServer) offlineCleanup() {
	agentInfo := websocketcore.GetAgent(s.Uid)
	if agentInfo == nil {
		return
	}

	// Agent断线，移除注册信息，推送 long_cli_status(offline) 给前端
	websocketcore.RemoveAgent(s.Uid)
	agentInfo.Status = wsconfig.AgentStatusOffline
	websocketcore.LongCliPushMsgToUid(wsconfig.MsgRoleServer, wsconfig.MsgRoleWeb, wsconfig.WsTypeLongCliStatus, s.Uid, agentInfo)

	// 清除更新推送记录，重连后能重新检查
	agentUpdatePushedMD5Lock.Lock()
	delete(agentUpdatePushedMD5, s.Uid)
	agentUpdatePushedMD5Lock.Unlock()
}

// 检测Agent是否需要更新
func (s *LongCliServer) checkAgentUpdate(ctx *gin.Context) {
	manager := websocketcore.GetManager(websocketcore.ConnLongCliAgent)
	agentInfo := websocketcore.GetAgent(s.Uid)
	if agentInfo == nil {
		libWs.WsLog(manager.Name(), fmt.Sprintf("uid=%d 未注册cli设备", s.Uid))
		return
	}
	// 检查Agent是否需要更新
	// 心跳时检查新版本（频率由全局缓存控制，5分钟内不会重复请求CDN）
	latestMD5 := getAgentBinaryMD5(manager.Name(), agentInfo.Os, agentInfo.Arch)
	if agentInfo.Version != "" && latestMD5 != "" && agentInfo.Version != latestMD5 {
		// 同一个MD5只推送一次，避免心跳频繁重复推送
		agentUpdatePushedMD5Lock.RLock()
		pushedMD5 := agentUpdatePushedMD5[s.Uid]
		agentUpdatePushedMD5Lock.RUnlock()
		if pushedMD5 == latestMD5 {
			return
		}

		// 推送 updating 状态给前端
		agentInfo.Status = wsconfig.AgentStatusUpdating
		websocketcore.LongCliPushMsgToUid(wsconfig.MsgRoleServer, wsconfig.MsgRoleWeb, wsconfig.WsTypeLongCliStatus, s.Uid, agentInfo)

		libWs.WsLog(manager.Name(), fmt.Sprintf("发现版本落后: uid=%d, agent=%s, latest=%s, 推送更新", s.Uid, agentInfo.Version, latestMD5))
		websocketcore.LongCliPushMsgToUid(wsconfig.MsgRoleServer, wsconfig.MsgRoleAgent, wsconfig.WsTypeLongCliUpdate, s.Uid, nil)

		// 记录已推送的MD5，同一个MD5不重复推送
		agentUpdatePushedMD5Lock.Lock()
		agentUpdatePushedMD5[s.Uid] = latestMD5
		agentUpdatePushedMD5Lock.Unlock()
	}
}
