package websocketcore

import (
	"errors"
	"sync"
	"time"

	wsconfig "github.com/armylong/armylong-go/internal/common/config/ws_config"
)

// CommandResult 一次性命令的最终执行结果
type CommandResult struct {
	ExitCode int    // 退出码，0=成功
	Output   string // 完整输出（stdout+stderr）
}

// 一次性命令的"请求-响应"关联表：msg_id -> 等待结果的 channel
var (
	pendingCommands     = map[string]chan CommandResult{}
	pendingCommandsLock sync.Mutex
)

// registerPendingCommand 登记一个等待结果的位置，返回结果 channel
func registerPendingCommand(msgId string) chan CommandResult {
	ch := make(chan CommandResult, 1) // 带 1 缓冲，Dispatch 时不会阻塞
	pendingCommandsLock.Lock()
	pendingCommands[msgId] = ch
	pendingCommandsLock.Unlock()
	return ch
}

// removePendingCommand 移除登记（超时/出错时清理，避免内存泄漏）
func removePendingCommand(msgId string) {
	pendingCommandsLock.Lock()
	delete(pendingCommands, msgId)
	pendingCommandsLock.Unlock()
}

// DispatchCommandResult BusinessRouter 收到 long_cli_command_result 时调用，
// 按 msg_id 把结果派发给等待方。没有等待方（如已超时被清理）则丢弃。
func DispatchCommandResult(msgId string, result CommandResult) {
	if msgId == "" {
		return
	}
	pendingCommandsLock.Lock()
	ch, ok := pendingCommands[msgId]
	if ok {
		delete(pendingCommands, msgId)
	}
	pendingCommandsLock.Unlock()
	if ok {
		ch <- result
	}
}

// RunCommand 推一条一次性命令给 uid 的 agent，同步等结果。
// agentTimeout: agent 侧命令执行上限(秒)，到点 kill；waitTimeout: server 侧等待上限(秒)，应 > agentTimeout
// 流程：先判在线 → 生成 msgId → 先登记 → 再推 → 再等，保证快命令结果不丢
func RunCommand(uid int64, command string, agentTimeout, waitTimeout int) (CommandResult, error) {
	if GetAgent(uid) == nil {
		return CommandResult{}, errors.New("agent 未在线")
	}

	// 先生成 msgId 并登记，再推命令，避免"结果比登记先到"的竞态
	msgId := generateMsgId()
	ch := registerPendingCommand(msgId)

	err := LongCliPushMsgToUid(
		wsconfig.MsgRoleServer, // from=server，agent 的 replyTo=server，结果回到 BusinessRouter
		wsconfig.MsgRoleAgent,
		wsconfig.WsTypeLongCliCommand,
		uid,
		LongCliCommandMsg{MsgId: msgId, Command: command, Timeout: agentTimeout},
	)
	if err != nil {
		removePendingCommand(msgId)
		return CommandResult{}, err
	}

	select {
	case r := <-ch:
		return r, nil
	case <-time.After(time.Duration(waitTimeout) * time.Second):
		removePendingCommand(msgId)
		return CommandResult{}, errors.New("命令执行超时")
	}
}
