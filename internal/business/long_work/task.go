package long_work

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	feishuBusiness "github.com/armylong/armylong-go/internal/business/feishu"
	feishuConfig "github.com/armylong/armylong-go/internal/common/config/feishu"
	feishuCs "github.com/armylong/armylong-go/internal/cs/feishu"
	longWorkCs "github.com/armylong/armylong-go/internal/cs/long_work"
	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
	libraryUtils "github.com/armylong/go-library/utils"
	larkbitable "github.com/larksuite/oapi-sdk-go/v3/service/bitable/v1"
	"github.com/spf13/cast"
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

	// 如果工作需要试标, 则用户只能创建一条任务, 第一条任务审核通过后才能继续创建新任务
	if workDetailModelData.Work.NeedTrial == longWorkModel.NeedTrialNeeded {
		taskList, err := longWorkModel.TbLongWorkTaskModel.ListTask(ctx, workId, uid, nil, "", "")
		if err != nil {
			return "", err
		}
		if len(taskList) == 1 && taskList[0].Status != longWorkModel.TaskStatusPassed {
			return "", errors.New("试标任务审核通过后才能继续创建新任务")
		}
	}

	taskId, err := longWorkModel.TbLongWorkTaskModel.Create(ctx, &longWorkModel.TbLongWorkTask{
		Uid:         uid,
		WorkId:      workId,
		RemoteTable: workDetailModelData.Work.RemoteTable,
		Status:      longWorkModel.TaskStatusNew,
	})
	if err != nil {
		return "", err
	}

	output, err = CommandBusiness.createTask(ctx, uid, taskId)
	if err != nil {
		// 命令执行失败补偿：删除刚创建的记录
		longWorkModel.TbLongWorkTaskModel.DeleteByTaskId(ctx, taskId)
		return "", err
	}

	return output, nil
}

// 通知上传任务(agent专用)
func (b *taskBusiness) PreSubmitTask(ctx context.Context, uid, workId, taskId int64) (output string, err error) {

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

	output, err = CommandBusiness.preSubmitTask(ctx, uid, taskId)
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
	_, err = WorkBusiness.GetWorkDetailModelData(ctx, uid, workId)
	if err != nil {
		return "", err
	}
	if localDelete {
		output, err = CommandBusiness.deleteTask(ctx, uid, taskId)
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

// 更新任务状态
func (b *taskBusiness) UpdateTaskStatus(ctx context.Context, workId int64, taskId int64) error {
	fmt.Println(`更新任务状态`, workId, taskId)

	tasks := []*longWorkModel.TbLongWorkTask{}
	if taskId > 0 {
		modelTask, err := longWorkModel.TbLongWorkTaskModel.GetByTaskId(ctx, taskId)
		if err != nil {
			return err
		}
		if modelTask == nil {
			return errors.New("任务不存在")
		}
		tasks = append(tasks, modelTask)
	} else if workId > 0 {
		modelTasks, err := longWorkModel.TbLongWorkTaskModel.ListTask(ctx, workId, 0, []int{longWorkModel.TaskStatusUserSubmit, longWorkModel.TaskStatusSystemSubmit, longWorkModel.TaskStatusPassed, longWorkModel.TaskStatusRejected}, "", "")
		if err != nil {
			return err
		}
		tasks = append(tasks, modelTasks...)
	}

	if len(tasks) > 0 {
		return b.updateTaskStatusByTasks(ctx, tasks)
	}

	works, err := longWorkModel.TbLongWorkModel.ListRunning(ctx)
	if err != nil {
		return err
	}

	for _, work := range works {
		modelTasks, err := longWorkModel.TbLongWorkTaskModel.ListTask(ctx, work.WorkId, 0, []int{longWorkModel.TaskStatusUserSubmit, longWorkModel.TaskStatusSystemSubmit, longWorkModel.TaskStatusPassed, longWorkModel.TaskStatusRejected}, "", "")
		if err != nil {
			return err
		}
		if len(modelTasks) == 0 {
			continue
		}
		if err := b.updateTaskStatusByTasks(ctx, modelTasks); err != nil {
			return err
		}
	}

	return nil
}

// 更新任务状态
func (b *taskBusiness) updateTaskStatusByTasks(ctx context.Context, tasks []*longWorkModel.TbLongWorkTask) error {

	// 获取每个表的配置
	tableConfigMap := make(map[string]*longWorkModel.RemoteTable)
	for _, task := range tasks {
		tableConfigMap[task.RemoteTable.TableId] = task.RemoteTable
	}

	// 获取每个表的record_id
	tableRecordIds := make(map[string][]string)
	for _, task := range tasks {
		if task.RemoteTable == nil {
			continue
		}
		if task.Data == nil {
			continue
		}
		for _, record := range *task.Data {
			tableRecordIds[task.RemoteTable.TableId] = append(tableRecordIds[task.RemoteTable.TableId], record.RecordId)
		}
	}

	// 获取单个record_id是否通过 0: 未审核 1: 审核通过 2: 审核不通过
	type recordStatus struct {
		Status int
		Reason string
	}
	recordStatusMap := make(map[string]recordStatus)
	for tableId, recordIds := range tableRecordIds {
		tableConfig := tableConfigMap[tableId]
		if tableConfig == nil || tableConfig.Token == "" || tableConfig.TableId == "" || len(recordIds) == 0 {
			continue
		}

		reqBody, err := json.Marshal(&larkbitable.BatchGetAppTableRecordReqBody{
			RecordIds: recordIds,
		})
		if err != nil {
			return fmt.Errorf("构建请求体失败: %v", err)
		}
		feishuReq := &feishuCs.FeishuProxyRequest{
			ApiPath:    feishuConfig.FeishuApiTablesBatchGetUrl(tableConfig.Token, tableConfig.TableId),
			HttpMethod: http.MethodPost,
			Body:       reqBody,
		}
		feishuApiResp, _err := feishuBusiness.FeishuProxyBusiness.ProxyFeishu(ctx, 1, feishuReq)
		// 反序列化到 SDK 结构体
		var feishuResp larkbitable.BatchGetAppTableRecordResp
		if err2 := json.Unmarshal(*feishuApiResp, &feishuResp); err2 != nil {
			return fmt.Errorf("解析飞书响应失败: %v", err2)
		}
		if _err != nil {
			return _err
		}
		if feishuResp.Code != 0 {
			return fmt.Errorf("查询飞书多维表格记录失败: %s", feishuResp.CodeError)
		}
		// recordId := *feishuResp.Data.Items[0].RecordId
		for _, record := range feishuResp.Data.Records {
			status, reason := b.recordStatus(ctx, record, tableConfig)
			recordStatusMap[*record.RecordId] = recordStatus{status, reason}
		}
	}

	for _, task := range tasks {
		var taskAuditStatus = longWorkModel.TaskStatusNew
		for _, taskDataItem := range *task.Data {
			recordStatusData := recordStatusMap[taskDataItem.RecordId]
			if !libraryUtils.InArray(recordStatusData.Status, []int{longWorkModel.TaskStatusPassed, longWorkModel.TaskStatusRejected}) {
				taskAuditStatus = longWorkModel.TaskStatusNew
				break
			} else {
				taskAuditStatus = recordStatusData.Status
				if recordStatusData.Status == longWorkModel.TaskStatusRejected {
					break
				}
			}
		}

		var taskAuditReason = ""
		for _, taskDataItem := range *task.Data {
			recordStatusData := recordStatusMap[taskDataItem.RecordId]
			taskAuditStatus = recordStatusData.Status
			if recordStatusData.Status == longWorkModel.TaskStatusRejected {
				taskAuditReason += fmt.Sprintf("record_id[%s]: %s\n", taskDataItem.RecordId, recordStatusData.Reason)
			}
		}

		if taskAuditStatus == longWorkModel.TaskStatusNew {
			continue
		}
		task.Status = taskAuditStatus
		task.AuditReason = taskAuditReason
		if err := longWorkModel.TbLongWorkTaskModel.Update(ctx, task); err != nil {
			return err
		}
	}

	return nil
}

func (b *taskBusiness) recordStatus(ctx context.Context, record *larkbitable.AppTableRecord, tableConfig *longWorkModel.RemoteTable) (status int, reason string) {

	// 审核通过
	var auditSuccess bool
	for _, auditSuccessItem := range tableConfig.AuditSuccess {
		cellValue := getTextFieldValue(record.Fields[auditSuccessItem.Field])
		if auditSuccessItem.Condition == longWorkModel.ConditionAnd {
			if cellValue == auditSuccessItem.Value {
				auditSuccess = true
			} else {
				auditSuccess = false
			}
		}
		if auditSuccessItem.Condition == longWorkModel.ConditionOr && cellValue == auditSuccessItem.Value {
			auditSuccess = true
			break
		}
	}

	// 审核不通过
	var auditReject bool
	for _, auditRejectItem := range tableConfig.AuditReject {
		cellValue := getTextFieldValue(record.Fields[auditRejectItem.Field])
		if auditRejectItem.Condition == longWorkModel.ConditionAnd {
			if cellValue == auditRejectItem.Value {
				auditReject = true
			} else {
				auditReject = false
			}
		}
		if auditRejectItem.Condition == longWorkModel.ConditionOr && cellValue == auditRejectItem.Value {
			auditReject = true
			break
		}
	}

	// 审核不通过原因
	var auditRejectReasonMap = make(map[string]string)
	for _, auditRejectItem := range tableConfig.AuditReject {
		auditRejectReasonMap[auditRejectItem.ReasonField] = getTextFieldValue(record.Fields[auditRejectItem.ReasonField])
	}
	reasonList := []string{}
	for reasonField, reasonValue := range auditRejectReasonMap {
		reasonList = append(reasonList, fmt.Sprintf("%s: %s", reasonField, reasonValue))
	}

	if auditSuccess && auditReject {
		// 废弃
		status = longWorkModel.TaskStatusNew
	} else if auditSuccess {
		// 审核通过
		status = longWorkModel.TaskStatusPassed
	} else if auditReject {
		// 审核不通过
		status = longWorkModel.TaskStatusRejected
	}

	return status, strings.Join(reasonList, "    ")
}

func getTextFieldValue(field interface{}) string {
	if field == nil {
		return ""
	}

	if cast.ToString(field) != "" {
		return cast.ToString(field)
	}

	arr, ok := field.([]interface{})
	if !ok || len(arr) == 0 {
		return ""
	}
	var result string
	for _, item := range arr {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if m["type"] == "text" {
			if text, ok := m["text"].(string); ok {
				result += text
			}
		}
	}
	return result
}
