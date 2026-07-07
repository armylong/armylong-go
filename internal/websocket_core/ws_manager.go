package websocketcore

import (
	"context"
	"fmt"

	"github.com/armylong/armylong-go/internal/common/webcache"
	libWs "github.com/armylong/go-library/service/websocket"
)

const (
	// 发送或接收角色
	MsgRoleWeb    = "web"
	MsgRoleAgent  = "agent"
	MsgRoleServer = "server"
)

const (
	ConnDefault      = "default"
	ConnLongChat     = "long_chat"
	ConnLongCliWeb   = "long_cli_web"
	ConnLongCliAgent = "long_cli_agent"
)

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
