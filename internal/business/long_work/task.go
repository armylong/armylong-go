package long_work

import (
	"context"
	"errors"

	longworkConfig "github.com/armylong/armylong-go/internal/common/config/long_work"
	longWorkCs "github.com/armylong/armylong-go/internal/cs/long_work"
	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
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

	taskId, err := longWorkModel.TbLongWorkTaskModel.Create(ctx, &longWorkModel.TbLongWorkTask{
		Uid:         uid,
		WorkId:      workId,
		Status:      longWorkModel.TaskStatusNew,
		RemoteTable: workDetailModelData.Work.RemoteTable,
	})

	if err == nil {
		err = CommandBusiness.createTask(ctx, uid, workDetailModelData.Work.Home, taskId)
		if err != nil {
			return err
		}
	}

	return err
}

// 提交任务
func (b *taskBusiness) SubmitTask(ctx context.Context, uid, workId, taskId int64, server string) error {

	modelTask, err := longWorkModel.TbLongWorkTaskModel.GetByUidAndWorkIdAndTaskId(ctx, uid, workId, taskId)
	if err != nil {
		return err
	}
	if modelTask == nil {
		return errors.New("任务不存在")
	}

	workDetailModelData, err := WorkBusiness.GetWorkDetailModelData(ctx, uid, workId)
	if err != nil {
		return err
	}
	if workDetailModelData.Work.Status != longWorkModel.WorkStatusRunning {
		return errors.New("工作未开始")
	}

	return CommandBusiness.submitTask(ctx, uid, workDetailModelData.Work.Home, taskId, workDetailModelData.Work.RemoteTable.Token, server)
}

// 删除任务
func (b *taskBusiness) DeleteTask(ctx context.Context, uid, workId int64, taskId int64, localDelete bool) error {
	workDetailModelData, err := WorkBusiness.GetWorkDetailModelData(ctx, uid, workId)
	if err != nil {
		return err
	}
	if localDelete {
		err := CommandBusiness.deleteTask(ctx, uid, workDetailModelData.Work.Home, taskId)
		if err != nil {
			return err
		}
	}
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

	for _, task := range tasks {
		if workDetailModelData.WorkUser.Uid != workDetailModelData.WorkUser.TokenUid {
			task.RemoteRecordId = ""
			task.RemoteTable = nil
		}
		ret.List = append(ret.List, &longWorkCs.TaskDetail{
			TbLongWorkTask: task,
			TaskHome:       longworkConfig.GetTaskHomePath(workDetailModelData.Work.Home, task.TaskId),
		})
	}

	return ret, nil
}
