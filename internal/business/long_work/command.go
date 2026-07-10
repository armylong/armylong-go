package long_work

import (
	"context"
	"fmt"

	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
	websocketcore "github.com/armylong/armylong-go/internal/websocket_core"
)

// 一次性命令超时配置
const (
	commandAgentTimeout = 3 // agent 侧命令执行上限(秒)，到点 kill
	commandWaitTimeout  = 5 // server 侧等待结果上限(秒)，应 > agent 超时，留出 kill 后回传时间
)

type commandBusiness struct{}

var CommandBusiness = &commandBusiness{}

// 从远程同步工作资源目录
func (b *commandBusiness) pullWorkResource(ctx context.Context, uid int64, workHome string) (output string, err error) {
	r, err := websocketcore.RunCommand(uid, fmt.Sprintf("long-cli long-work pull-work --workHome=%s", workHome), commandAgentTimeout, commandWaitTimeout)
	if err != nil {
		return "", err
	}
	if r.ExitCode != 0 {
		return "", fmt.Errorf("从远程同步工作资源目录 失败(%d): %s", r.ExitCode, r.Output)
	}
	return r.Output, nil
}

// 创建任务目录
func (b *commandBusiness) createTask(ctx context.Context, uid int64, workHome string, taskId int64) (output string, err error) {
	r, err := websocketcore.RunCommand(uid, fmt.Sprintf("long-cli long-work create-task --workHome=%s --taskId=%d", workHome, taskId), commandAgentTimeout, commandWaitTimeout)
	if err != nil {
		return "", err
	}
	if r.ExitCode != 0 {
		return "", fmt.Errorf("创建任务目录 失败(%d): %s", r.ExitCode, r.Output)
	}
	return r.Output, nil
}

// 删除任务目录
func (b *commandBusiness) deleteTask(ctx context.Context, uid int64, workHome string, taskId int64) (output string, err error) {
	r, err := websocketcore.RunCommand(uid, fmt.Sprintf("long-cli long-work delete-task --workHome=%s --taskId=%d", workHome, taskId), commandAgentTimeout, commandWaitTimeout)
	if err != nil {
		return "", err
	}
	if r.ExitCode != 0 {
		return "", fmt.Errorf("删除任务目录 失败(%d): %s", r.ExitCode, r.Output)
	}
	return r.Output, nil
}

// 通知上传任务(agent专用)
func (b *commandBusiness) preSubmitTask(ctx context.Context, tableToken string, server string, workHome string, task *longWorkModel.TbLongWorkTask) (output string, err error) {
	r, err := websocketcore.RunCommand(task.Uid, fmt.Sprintf("long-cli long-work submit-task --workHome=%s --taskId=%d --workId=%d --tableToken=%s --dataHash=%s --server=%s", workHome, task.TaskId, task.WorkId, tableToken, task.DataHash, server), 260, 280)
	if err != nil {
		return "", err
	}
	if r.ExitCode != 0 {
		return "", fmt.Errorf("提交任务 失败(%d): %s", r.ExitCode, r.Output)
	}
	return r.Output, nil
}
