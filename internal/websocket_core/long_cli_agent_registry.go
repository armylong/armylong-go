package websocketcore

import (
	"sync"
)

const (
	AgentStatusOnline   = "online"
	AgentStatusOffline  = "offline"
	AgentStatusUpdating = "updating"
)

// AgentInfo 记录在线Agent的信息
type AgentInfo struct {
	Os        string `json:"os"`         // 操作系统(例如: linux, darwin)
	Arch      string `json:"arch"`       // 架构(例如: amd64, arm64)
	MachineId string `json:"machine_id"` // 机器id(agent自己获取的用户设备id)
	Version   string `json:"version"`    // 版本号(也就是Agent客户端的md5值, 服务端下发的)
	Status    string `json:"status"`     // 状态(online/offline/update)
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
