package long_work

import (
	"context"
	"fmt"
	"time"

	"path/filepath"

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

// 获取任务目录
func (b *commandBusiness) GetTaskHome(ctx context.Context, uid int64, workHome string, taskId int64) string {
	if workHome == "" {
		return ""
	}

	taskHome := fmt.Sprintf("task_%s_%d", time.Now().Format("20060102"), taskId)

	return filepath.Join("~", longworkConfig.SystemHome, workHome, longworkConfig.TaskHome, taskHome)
}

// 更新工作资源目录
func (b *commandBusiness) updateWorkResource(ctx context.Context, uid int64, workHome string) error {
	r, err := websocketcore.RunCommand(uid, fmt.Sprintf("long-cli update-resource --workHome=%s", workHome), commandAgentTimeout, commandWaitTimeout)
	if err != nil {
		return err
	}
	if r.ExitCode != 0 {
		return fmt.Errorf("更新工作资源目录 失败(%d): %s", r.ExitCode, r.Output)
	}
	return nil
}

// 创建任务目录
func (b *commandBusiness) createTaskDir(ctx context.Context, uid int64, workHome string, taskId int64) error {
	taskHome := b.GetTaskHome(ctx, uid, workHome, taskId)
	if taskHome == "" {
		return fmt.Errorf("任务目录不能为空")
	}

	// 更新工作资源目录
	if err := b.updateWorkResource(ctx, uid, workHome); err != nil {
		return err
	}

	r, err := websocketcore.RunCommand(uid, fmt.Sprintf("mkdir -p %s", taskHome), commandAgentTimeout, commandWaitTimeout)
	if err != nil {
		return err
	}
	if r.ExitCode != 0 {
		return fmt.Errorf("创建任务目录 失败(%d): %s", r.ExitCode, r.Output)
	}
	return nil
}

// 删除任务目录
func (b *commandBusiness) deleteTaskDir(ctx context.Context, uid int64, workHome string, taskId int64) error {
	taskHome := b.GetTaskHome(ctx, uid, workHome, taskId)
	if taskHome == "" {
		return fmt.Errorf("任务目录不能为空")
	}
	r, err := websocketcore.RunCommand(uid, fmt.Sprintf("rm -rf %s", taskHome), commandAgentTimeout, commandWaitTimeout)
	if err != nil {
		return err
	}
	if r.ExitCode != 0 {
		return fmt.Errorf("删除任务目录 失败(%d): %s", r.ExitCode, r.Output)
	}
	return nil
}
