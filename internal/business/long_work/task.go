package long_work

import (
	"context"
	"errors"
	"time"

	longworkConfig "github.com/armylong/armylong-go/internal/common/config/long_work"
	longWorkCs "github.com/armylong/armylong-go/internal/cs/long_work"
	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
)

// 任务管理
type taskBusiness struct{}

var TaskBusiness = &taskBusiness{}

// 创建任务
func (b *taskBusiness) CreateTask(ctx context.Context, uid, workId int64) (output string, err error) {
	workDetailModelData, err := WorkBusiness.GetWorkDetailModelData(ctx, uid, workId)
	if err != nil {
		return "", err
	}
	if workDetailModelData.Work.Status != longWorkModel.WorkStatusRunning {
		return "", errors.New("工作未开始")
	}

	taskId, err := longWorkModel.TbLongWorkTaskModel.Create(ctx, &longWorkModel.TbLongWorkTask{
		Uid:         uid,
		WorkId:      workId,
		Status:      longWorkModel.TaskStatusNew,
		RemoteTable: workDetailModelData.Work.RemoteTable,
	})
	if err != nil {
		return "", err
	}
	localPath := longworkConfig.GetTaskHomePath(workDetailModelData.Work.Home, taskId)

	err = longWorkModel.TbLongWorkTaskModel.UpdateByPkId(ctx, &longWorkModel.TbLongWorkTask{
		TaskId:    taskId,
		LocalPath: localPath,
	}, "local_path")
	if err != nil {
		return "", err
	}

	output, err = CommandBusiness.createTask(ctx, uid, workDetailModelData.Work.Home, taskId)
	if err != nil {
		return "", err
	}

	return output, nil
}

// 通知上传任务(agent专用)
func (b *taskBusiness) PreSubmitTask(ctx context.Context, uid, workId, taskId int64, server string) (output string, err error) {

	modelTask, err := longWorkModel.TbLongWorkTaskModel.GetByUidAndWorkIdAndTaskId(ctx, uid, workId, taskId)
	if err != nil {
		return "", err
	}
	if modelTask == nil {
		return "", errors.New("任务不存在")
	}

	workDetailModelData, err := WorkBusiness.GetWorkDetailModelData(ctx, uid, workId)
	if err != nil {
		return "", err
	}
	if workDetailModelData.Work.Status != longWorkModel.WorkStatusRunning {
		return "", errors.New("工作未开始")
	}

	output, err = CommandBusiness.preSubmitTask(ctx, workDetailModelData.Work.RemoteTable.Token, server, workDetailModelData.Work.Home, modelTask)
	if err != nil {
		return "", err
	}
	return output, nil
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
func (b *taskBusiness) DeleteTask(ctx context.Context, uid, workId int64, taskId int64, localDelete bool) (output string, err error) {
	workDetailModelData, err := WorkBusiness.GetWorkDetailModelData(ctx, uid, workId)
	if err != nil {
		return "", err
	}
	if localDelete {
		output, err = CommandBusiness.deleteTask(ctx, uid, workDetailModelData.Work.Home, taskId)
		if err != nil {
			return "", err
		}
	}
	return output, longWorkModel.TbLongWorkTaskModel.DeleteByUidAndWorkIdAndTaskId(ctx, uid, workId, taskId)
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

	for _, task := range tasks {
		if workDetailModelData.WorkUser.Uid != workDetailModelData.WorkUser.TokenUid {
			task.RemoteRecordId = ""
			task.RemoteTable = nil
		}
		ret.List = append(ret.List, task)
	}

	return ret, nil
}

// 获取任务详情 agent专用
func (b *taskBusiness) GetTaskDetail(ctx context.Context, uid int64, taskId int64) (ret *longWorkModel.TbLongWorkTask, err error) {
	return longWorkModel.TbLongWorkTaskModel.GetByUidAndTaskId(ctx, uid, taskId)
}
