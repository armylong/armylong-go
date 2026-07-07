package long_work

import (
	"context"
	"errors"
	"time"

	wsconfig "github.com/armylong/armylong-go/internal/common/config/ws_config"
	longWorkCs "github.com/armylong/armylong-go/internal/cs/long_work"
	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
	websocketcore "github.com/armylong/armylong-go/internal/websocket_core"
)

// 任务管理
type taskBusiness struct{}

var TaskBusiness = &taskBusiness{}

// 创建任务
func (b *taskBusiness) CreateTask(ctx context.Context, uid, workId int64) error {
	workDetailModelData, err := WorkBusiness.GetWorkDetailModelData(ctx, uid, workId)
	if err != nil {
		return err
	}
	if workDetailModelData.Work.Status != longWorkModel.WorkStatusRunning {
		return errors.New("工作未开始")
	}

	_, err = longWorkModel.TbLongWorkTaskModel.Create(ctx, &longWorkModel.TbLongWorkTask{
		Uid:         uid,
		WorkId:      workId,
		Status:      longWorkModel.TaskStatusNew,
		RemoteTable: workDetailModelData.Work.RemoteTable,
	})

	if err == nil {
		msgId, err := websocketcore.LongCliPushCommandToUid(
			wsconfig.MsgRoleWeb,
			wsconfig.MsgRoleAgent,
			wsconfig.WsTypeLongCliCommand,
			uid,
			"pwd",
		)
		if err != nil {
			return err
		}
		_ = msgId
	}

	return err
}

// 提交任务
func (b *taskBusiness) SubmitTask(ctx context.Context, task *longWorkModel.TbLongWorkTask) error {

	if task.DataHash == "" {
		return errors.New("数据哈希不能为空")
	}
	if task.Data == nil {
		return errors.New("数据不能为空")
	}

	modelTask, err := longWorkModel.TbLongWorkTaskModel.GetByUidAndWorkIdAndTaskId(ctx, task.Uid, task.WorkId, task.TaskId)
	if err != nil {
		return err
	}
	if modelTask == nil {
		return errors.New("任务不存在")
	}

	workDetailModelData, err := WorkBusiness.GetWorkDetailModelData(ctx, task.Uid, task.WorkId)
	if err != nil {
		return err
	}
	if workDetailModelData.Work.Status != longWorkModel.WorkStatusRunning {
		return errors.New("工作未开始")
	}

	modelTask.DataHash = task.DataHash
	modelTask.Data = task.Data
	modelTask.Status = longWorkModel.TaskStatusUserSubmit
	modelTask.SubmittedAt = time.Now()

	return longWorkModel.TbLongWorkTaskModel.Update(ctx, modelTask)
}

// 删除任务
func (b *taskBusiness) DeleteTask(ctx context.Context, uid, workId int64, taskId int64) error {
	return longWorkModel.TbLongWorkTaskModel.DeleteByUidAndWorkIdAndTaskId(ctx, uid, workId, taskId)
}

// 获取工作的任务列表
func (b *taskBusiness) GetWorkTasks(ctx context.Context, uid int64, workId int64) (ret longWorkCs.GetWorkTasksResponse, err error) {
	workDetailModelData, err := WorkBusiness.GetWorkDetailModelData(ctx, uid, workId)
	if err != nil {
		return ret, err
	}

	tasks, err := longWorkModel.TbLongWorkTaskModel.ListByUidAndWorkId(ctx, uid, workId)
	if err != nil {
		return ret, err
	}

	if workDetailModelData.WorkUser.Uid != workDetailModelData.WorkUser.TokenUid {
		for _, task := range tasks {
			task.RemoteRecordId = ""
			task.RemoteTable = nil
		}
	}

	ret.List = tasks
	return ret, nil
}
