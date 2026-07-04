package websocket

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	longWorkBiz "github.com/armylong/armylong-go/internal/business/long_work"
	"github.com/armylong/armylong-go/internal/common/config"
	"github.com/armylong/armylong-go/internal/middlewares"
	longCliModel "github.com/armylong/armylong-go/internal/model/long_cli"
	websocketregistry "github.com/armylong/armylong-go/internal/websocket_registry"
	libWs "github.com/armylong/go-library/service/websocket"
	"github.com/gin-gonic/gin"
	"github.com/spf13/cast"
)

// 更新检查间隔
const updateCheckInterval = 5 * time.Minute

// agentBinaryMD5Cache 缓存各平台二进制的MD5，避免每次请求都算
var agentBinaryMD5Cache = map[string]md5CacheEntry{}
var agentBinaryMD5CacheLock sync.RWMutex

// md5CacheEntry MD5缓存条目
type md5CacheEntry struct {
	md5     string
	modTime time.Time // 文件修改时间，用于判断缓存是否过期
}

// getAgentBinaryMD5 从CDN获取指定平台Agent二进制的MD5（带缓存）
func getAgentBinaryMD5(channel, osName, arch string) string {
	key := osName + "-" + arch

	// 检查缓存，5分钟内直接返回
	agentBinaryMD5CacheLock.RLock()
	cache, ok := agentBinaryMD5Cache[key]
	agentBinaryMD5CacheLock.RUnlock()

	if ok && time.Since(cache.modTime) < updateCheckInterval {
		return cache.md5
	}

	// 从CDN读取 .md5 文件
	url := config.LongCliCDNBaseURL + "long-cli-" + key + ".md5"
	resp, err := http.Get(url)
	if err != nil {
		libWs.WsLog(channel, fmt.Sprintf("获取MD5失败: %v", err))
		if ok {
			return cache.md5 // 请求失败时返回旧缓存
		}
		return ""
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		libWs.WsLog(channel, fmt.Sprintf("读取MD5失败: %v", err))
		if ok {
			return cache.md5
		}
		return ""
	}

	md5Str := strings.TrimSpace(string(data))

	// 更新缓存
	agentBinaryMD5CacheLock.Lock()
	agentBinaryMD5Cache[key] = md5CacheEntry{
		md5:     md5Str,
		modTime: time.Now(),
	}
	agentBinaryMD5CacheLock.Unlock()

	return md5Str
}

// RegisterMachine 注册cli设备
func registerMachine(uid int64, os string, machineId string) error {

	if uid <= 0 {
		return fmt.Errorf("用户id不能为空")
	}
	if os == "" {
		return fmt.Errorf("操作系统不能为空")
	}
	if machineId == "" {
		return fmt.Errorf("设备id不能为空")
	}

	// 注册设备
	if err := longCliModel.TbLongCliUserMachineModel.Upsert(context.Background(), &longCliModel.TbLongCliUserMachine{
		Uid:       uid,
		Os:        os,
		MachineId: machineId,
	}); err != nil {
		return err
	}

	// 异步调用龙的工作系统注册设备
	go func() {
		if err := longWorkBiz.UserBusiness.RegisterWorkUser(context.Background(), uid, os, machineId); err != nil {
			libWs.WsLog(`agent`, fmt.Sprintf("龙的工作系统: 用户注册失败: %s", err.Error()))
		}
	}()

	return nil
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
func LongCliHandleWeb(ctx *gin.Context) {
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
	manager := GetManager(ConnLongCliWeb)
	if manager == nil {
		return
	}
	client := manager.AddConn(userInfo.Uid, conn)
	defer func() {
		// RemoveConn 自动清理群组关系
		manager.RemoveConn(userInfo.Uid, client)
		_ = client.Close()
	}()

	// web连接后立即推送当前agent状态
	agentInfo := websocketregistry.GetAgent(userInfo.Uid)
	if agentInfo == nil {
		agentInfo = &websocketregistry.AgentInfo{Status: "offline"}
	}
	wsMsg := libWs.NewMessage(MsgRoleServer, MsgRoleWeb, config.WsTypeLongCliStatus, agentInfo)
	manager.PushToUsers([]int64{userInfo.Uid}, wsMsg)

	// 读取循环：根据 msg.To 路由
	for {
		msg := manager.ReadMessage(conn)
		if msg == nil {
			break
		}

		// agent:<uid> 格式表示发给指定用户的agent
		parts := strings.SplitN(fmt.Sprintf("%v", msg.To), ":", 2)
		msg.To = parts[0]
		targetUid := userInfo.Uid
		if len(parts) > 1 {
			targetUid = cast.ToInt64(parts[1])
		}

		switch msg.To {
		case MsgRoleAgent:
			// 前端发给Agent的消息，直接转发
			// 转发给其他用户的agent时，from 带上管理员uid用于回传
			if targetUid != userInfo.Uid {
				msg.From = fmt.Sprintf("%s:%d", msg.From, userInfo.Uid)
			}
			agentManager := GetManager(ConnLongCliAgent)
			if agentManager != nil {
				wsMsg := libWs.NewMessage(msg.From, msg.To, msg.Type, msg.Data)
				agentManager.PushToUsers([]int64{targetUid}, wsMsg)
			}

		case MsgRoleServer:
			// 发给服务端的消息（如心跳）
			switch msg.Type {
			case libWs.WsTypePing:
				// 心跳，忽略
			}
		}
	}
}

// LongCliHandleAgentWebSocket 处理Agent端WebSocket连接请求
// 鉴权方式：通过query参数 ?token=xxx 传入登录token
// 连接即注册：os/arch/version 通过query参数传入，连接成功自动注册并通知前端
func LongCliHandleAgent(ctx *gin.Context) {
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

	// 从query参数读取Agent信息，连接即注册
	agentInfo := &websocketregistry.AgentInfo{
		Os:        ctx.Query("os"),
		MachineId: ctx.Query("machine_id"),
		Arch:      ctx.Query("arch"),
		Version:   ctx.Query("version"),
		Status:    websocketregistry.AgentStatusOnline,
	}

	// 注册cli设备
	if err := registerMachine(userInfo.Uid, agentInfo.Os, agentInfo.MachineId); err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"message": fmt.Sprintf("注册cli设备失败: %s", err.Error())})
		return
	}

	websocketregistry.SetAgent(userInfo.Uid, agentInfo)

	conn, err := libWs.Upgrade(ctx)
	if err != nil {
		return
	}

	// AddConn 自动调用 resolver.GetGroups(uid) 加入群组
	manager := GetManager(ConnLongCliAgent)
	if manager == nil {
		return
	}
	client := manager.AddConn(userInfo.Uid, conn)
	defer func() {
		// RemoveConn 自动清理群组关系
		manager.RemoveConn(userInfo.Uid, client)
		_ = client.Close()
	}()

	// 推送 long_cli_status(online) 给前端
	webManager := GetManager(ConnLongCliWeb)
	if webManager != nil {
		wsMsg := libWs.NewMessage(MsgRoleServer, MsgRoleWeb, config.WsTypeLongCliStatus, agentInfo)
		webManager.PushToUsers([]int64{userInfo.Uid}, wsMsg)
	}

	// 读取循环：根据 msg.To 路由，不再逐个 type 判断
	for {
		// 检查新版本（频率由全局缓存控制，5分钟内不会重复请求CDN）
		latestMD5 := getAgentBinaryMD5(manager.Name(), agentInfo.Os, agentInfo.Arch)
		if agentInfo.Version != "" && latestMD5 != "" && agentInfo.Version != latestMD5 {
			libWs.WsLog(manager.Name(), fmt.Sprintf("发现版本落后: agent=%s, latest=%s, 推送更新", agentInfo.Version, latestMD5))
			wsMsg := libWs.NewMessage(MsgRoleServer, MsgRoleAgent, config.WsTypeLongCliUpdate, nil)
			manager.PushToUsers([]int64{userInfo.Uid}, wsMsg)

			// 推送 updating 状态给前端
			if webManager != nil {
				agentInfo.Status = websocketregistry.AgentStatusUpdate
				statusMsg := libWs.NewMessage(MsgRoleServer, MsgRoleWeb, config.WsTypeLongCliStatus, agentInfo)
				webManager.PushToUsers([]int64{userInfo.Uid}, statusMsg)
			}
		}

		// 读取消息
		msg := manager.ReadMessage(conn)
		if msg == nil {
			break
		}

		// web:<uid> 格式表示发给指定用户的前端
		parts := strings.SplitN(fmt.Sprintf("%v", msg.To), ":", 2)
		msg.To = parts[0]
		targetUid := userInfo.Uid
		if len(parts) > 1 {
			targetUid = cast.ToInt64(parts[1])
		}

		// 根据 msg.To 路由
		switch msg.To {
		case MsgRoleWeb:
			// Agent发给前端的消息，直接转发
			webManager := GetManager(ConnLongCliWeb)
			if webManager != nil {
				wsMsg := libWs.NewMessage(msg.From, msg.To, msg.Type, msg.Data)
				webManager.PushToUsers([]int64{targetUid}, wsMsg)
			}

		case MsgRoleServer:
			// 发给服务端的消息（如心跳）
			switch msg.Type {
			case libWs.WsTypePing:
				// Agent心跳，保活
			}
		}
	}

	// Agent断线，移除注册信息，推送 long_cli_status(offline) 给前端
	websocketregistry.RemoveAgent(userInfo.Uid)
	webManager = GetManager(ConnLongCliWeb)
	if webManager != nil {
		agentInfo.Status = websocketregistry.AgentStatusOffline
		wsMsg := libWs.NewMessage(MsgRoleServer, MsgRoleWeb, config.WsTypeLongCliStatus, agentInfo)
		webManager.PushToUsers([]int64{userInfo.Uid}, wsMsg)
	}
}
