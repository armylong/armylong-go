package long_work

import (
	"context"
	"fmt"
	"time"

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

// 获取系统总目录
func (b *commandBusiness) GetSystemPath(ctx context.Context) string {
	return longworkConfig.SystemPath
}

// 获取工作目录
func (b *commandBusiness) GetWorkHome(ctx context.Context, uid int64) string {
	return fmt.Sprintf("%s/%d", longworkConfig.SystemPath, uid)
}

// 获取任务目录
func (b *commandBusiness) GetTaskHome(ctx context.Context, uid int64, workHome string, taskId int64) string {
	taskHome := fmt.Sprintf("task_%s_%d", time.Now().Format("20060102"), taskId)

	return fmt.Sprintf("%s/%s/%s", longworkConfig.SystemPath, workHome, taskHome)
}

// 创建任务目录
func (b *commandBusiness) createTaskDir(ctx context.Context, uid int64, workHome string, taskId int64) error {
	r, err := websocketcore.RunCommand(uid, fmt.Sprintf("mkdir -p %s", b.GetTaskHome(ctx, uid, workHome, taskId)), commandAgentTimeout, commandWaitTimeout)
	if err != nil {
		return err
	}
	if r.ExitCode != 0 {
		return fmt.Errorf("创建任务目录 失败(%d): %s", r.ExitCode, r.Output)
	}
	return nil
}
