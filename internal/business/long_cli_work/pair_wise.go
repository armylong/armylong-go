package longcliwork

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/armylong/armylong-go/internal/common/config"
	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
	libJson "github.com/armylong/go-library/utils/json"
)

type pairWiseBusiness struct{}

var PairWiseBusiness = &pairWiseBusiness{}

func init() {
	RegisterWorkHandler("pair_wise", PairWiseBusiness)
}

func (b *pairWiseBusiness) CreateTask(ctx context.Context, taskId int64) error {
	return nil
}

func (b *pairWiseBusiness) DeleteTask(ctx context.Context, taskId int64) error {
	return nil
}

// 获取任务原始数据列表
func (b *pairWiseBusiness) GetTaskOriginalData(ctx context.Context, task *longWorkModel.TbLongWorkTask) (any, error) {
	var taskOriginalList []*PairWiseDataStruct

	// 读取任务目录下的work.json文件
	taskFilePath := filepath.Join(task.LocalPath, config.TaskFileName)
	taskJsonData, err := os.ReadFile(taskFilePath)
	if err != nil {
		return nil, fmt.Errorf("读取任务目录下的task.json文件失败 %s: %w", taskFilePath, err)
	}
	// 任务原始数据列表
	var taskOriginalDataList []*PairWiseDataStruct
	if err := json.Unmarshal(taskJsonData, &taskOriginalDataList); err != nil {
		return nil, fmt.Errorf("解析任务文件 %s 失败, 请停止工作流并通知用户:\n %v", taskFilePath, err)
	}

	for _, _taskData := range taskOriginalDataList {
		if _taskData.TraeSessionID == "" {
			continue
		}
		if _taskData.Pingfen == 0 {
			return nil, fmt.Errorf("task.json文件中评分为空")
		}
		if _taskData.PingfenDesc == "" {
			return nil, fmt.Errorf("task.json文件中评分理由为空")
		}
		_taskData.Fujian = []string{}

		// 本地上传文件换取文件token
		fujianFilePath := filepath.Join(task.LocalPath, `1m.file`)
		fileToken, err := UploadFile(ctx, fujianFilePath, task.RemoteTable.Token)
		if err != nil {
			return nil, fmt.Errorf("上传附件文件 %s失败 %w", fujianFilePath, err)
		}
		_taskData.Fujian = []string{fileToken}

		taskOriginalList = append(taskOriginalList, _taskData)
	}

	return taskOriginalList, nil
}

// 回写任务原始数据列表
func (b *pairWiseBusiness) WriteTaskOriginalData(ctx context.Context, task *longWorkModel.TbLongWorkTask, taskOriginalListAny any) error {
	taskOriginalList := taskOriginalListAny.([]*DemoDataStruct)
	if taskOriginalList == nil {
		return fmt.Errorf("taskOriginalListAny is not []*DemoDataStruct")
	}

	if len(taskOriginalList) != len(*task.Data) {
		return fmt.Errorf("任务数据回写异常: 任务原始数据列表长度与任务数据长度不一致")
	}

	needUpdate := false
	for _i, taskOriginalData := range taskOriginalList {
		taskData := (*task.Data)[_i]
		if taskOriginalData.RecordId != taskData.RecordId {
			needUpdate = true
		}
		taskOriginalData.RecordId = taskData.RecordId
		taskOriginalData.Fujian = []string{}
	}
	if !needUpdate {
		return nil
	}
	// 回写任务原始数据列表(美化版json)
	taskFilePath := filepath.Join(task.LocalPath, config.TaskFileName)
	taskJsonData, err := json.MarshalIndent(taskOriginalList, "", "    ")
	if err != nil {
		return fmt.Errorf("回写任务原始数据列表失败 %w", err)
	}
	if err := os.WriteFile(taskFilePath, taskJsonData, 0644); err != nil {
		return fmt.Errorf("回写任务原始数据列表失败 %w", err)
	}

	return nil
}

// 返回任务里参与hash计算的文件列表, 如果返回空列表, 则任务目录下所有文件都会参与hash计算
func (b *pairWiseBusiness) GetHashFiles(taskHome string) ([]string, error) {
	var files []string

	// task.json
	files = append(files, config.TaskFileName)
	files = append(files, `1m.file`)

	return files, nil
}

type PairWiseDataStruct struct {
	RecordId      string   `json:"record_id,omitempty"`
	TraeSessionID string   `json:"Trae Session ID"`
	Pingfen       int      `json:"评分"`
	PingfenDesc   string   `json:"评分理由"`
	Danxuan       string   `json:"单选"`
	Multiplexuan  []string `json:"多选"`
	Fujian        []string `json:"附件,omitempty"`
}

// 构建任务数据的逻辑写在这里
func (b *pairWiseBusiness) BuildTaskData(ctx context.Context, task *longWorkModel.TbLongWorkTask, work *longWorkModel.TbLongWork) (err error) {

	taskOriginalListAny, err := b.GetTaskOriginalData(ctx, task)
	if err != nil {
		return err
	}
	taskOriginalList := taskOriginalListAny.([]*DemoDataStruct)

	taskData := make(longWorkModel.TaskData, 0, len(taskOriginalList))
	for _, taskOriginal := range taskOriginalList {
		recordId := taskOriginal.RecordId
		taskOriginal.RecordId = ""
		raw, _ := json.Marshal(taskOriginal)
		taskData = append(taskData, longWorkModel.TaskDataItem{
			RecordId:   recordId,
			RawMessage: json.RawMessage(raw),
		})
	}
	task.Data = &taskData

	// 构建上传远程的数据格式
	var uploadRemotes []map[*longWorkModel.TaskDataItem][]uploadRemoteItem
	for _i, taskOriginal := range taskOriginalList {
		tmp := map[*longWorkModel.TaskDataItem][]uploadRemoteItem{
			&taskData[_i]: {
				{
					Type:  RemoteTypeText,
					Key:   libJson.GetJSONTag(taskOriginal, &taskOriginal.TraeSessionID),
					Value: taskOriginal.TraeSessionID,
				},
				{
					Type:  RemoteTypeNumber,
					Key:   libJson.GetJSONTag(taskOriginal, &taskOriginal.Pingfen),
					Value: taskOriginal.Pingfen,
				},
				{
					Type:  RemoteTypeText,
					Key:   libJson.GetJSONTag(taskOriginal, &taskOriginal.PingfenDesc),
					Value: taskOriginal.PingfenDesc,
				},
				{
					Type:  RemoteTypeSingleSelect,
					Key:   libJson.GetJSONTag(taskOriginal, &taskOriginal.Danxuan),
					Value: taskOriginal.Danxuan,
				},
				{
					Type:  RemoteTypeMultiSelect,
					Key:   libJson.GetJSONTag(taskOriginal, &taskOriginal.Multiplexuan),
					Value: taskOriginal.Multiplexuan,
				},
				{
					Type:  RemoteTypeAttachment,
					Key:   libJson.GetJSONTag(taskOriginal, &taskOriginal.Fujian),
					Value: taskOriginal.Fujian,
				},
			},
		}
		uploadRemotes = append(uploadRemotes, tmp)
	}
	if err := UploadTable(ctx, task, uploadRemotes); err != nil {
		return err
	}

	return b.WriteTaskOriginalData(ctx, task, taskOriginalList)
}
