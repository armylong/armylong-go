package long_work

import (
	"context"
	"fmt"

	longworkConfig "github.com/armylong/armylong-go/internal/common/config/long_work"
	websocketcore "github.com/armylong/armylong-go/internal/websocket_core"
)

// 一次性命令超时配置
const (
	commandAgentTimeout = 3 // agent 侧命令执行上限(秒)，到点 kill
	commandWaitTimeout  = 5 // server 侧等待结果上限(秒)，应 > agent 超时，留出 kill 后回传时间
)

type commandBusiness struct{}

var CommandBusiness = &commandBusiness{}

// 初始化工作目录
func (b *commandBusiness) initWorkDir(ctx context.Context, uid int64, workSpace string) error {
	r, err := websocketcore.RunCommand(uid, "mkdir -p ~/works/", commandAgentTimeout, commandWaitTimeout)
	if err != nil {
		return err
	}
	if r.ExitCode != 0 {
		return fmt.Errorf("mkdir 失败(%d): %s", r.ExitCode, r.Output)
	}
	return nil
}

// 创建任务目录
func (b *commandBusiness) createTaskDir(ctx context.Context, uid int64, taskId int64) error {
	r, err := websocketcore.RunCommand(uid, fmt.Sprintf("mkdir -p %s/%d/", longworkConfig.WorkHome, taskId), commandAgentTimeout, commandWaitTimeout)
	fmt.Println(r)
	if err != nil {
		return err
	}
	if r.ExitCode != 0 {
		return fmt.Errorf("mkdir 失败(%d): %s", r.ExitCode, r.Output)
	}
	return nil
}
