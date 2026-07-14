package longcliwork

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/armylong/armylong-go/internal/common/config"
	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
)

type soloCodeBusiness struct{}

var SoloCodeBusiness = &soloCodeBusiness{}

type SoloCoderTask struct {
	RecordId         string `json:"record_id,omitempty"`
	TraeSessionID    string `json:"Trae Session ID"`
	Round            string `json:"轮次,omitempty"`
	UserPrompt       string `json:"User Prompt,omitempty"`
	TaskType         string `json:"任务类型,omitempty"`
	BusinessDomain   string `json:"业务领域,omitempty"`
	ModifyScope      string `json:"修改范围"`
	IsCompleted      string `json:"任务是否完成"`
	IsSatisfied      string `json:"产物及过程是否满意"`
	DissatisfyReason string `json:"不满意原因"`
	GithubURL        string `json:"github地址,omitempty"`
	CommitID         string `json:"commit id,omitempty"`
	BranchOrFolder   string `json:"分支/文件夹,omitempty"`
	LogTrace         string `json:"日志轨迹,omitempty"`
	// Screenshots      string `json:"截图(userprompt附件/产物/运行结果/对话),omitempty"`
	Screenshots string `json:"截图（userprompt附件/产物/运行结果/对话）,omitempty"`
}

func init() {
	RegisterWorkHandler("solo-coder2", SoloCodeBusiness)
}

func (b *soloCodeBusiness) CreateTask(ctx context.Context, taskId int64) error {
	return nil
}

func (b *soloCodeBusiness) DeleteTask(ctx context.Context, taskId int64) error {
	return nil
}

// GetHashFiles 返回任务里参与hash计算的文件列表, 如果返回空列表, 则任务目录下所有文件都会参与hash计算
func (b *soloCodeBusiness) GetHashFiles(taskHome string) ([]string, error) {
	var files []string

	// work.json
	files = append(files, config.WorkFileName)

	// round_*.log
	entries, err := os.ReadDir(taskHome)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasPrefix(entry.Name(), "round_") && strings.HasSuffix(entry.Name(), ".log") {
			files = append(files, entry.Name())
		}
	}

	return files, nil
}

// 获取任务原始数据列表
func (b *soloCodeBusiness) GetTaskOriginalData(ctx context.Context, task *longWorkModel.TbLongWorkTask) (any, error) {
	return nil, nil
}

// 回写任务原始数据列表
func (b *soloCodeBusiness) WriteTaskOriginalData(ctx context.Context, task *longWorkModel.TbLongWorkTask, taskOriginalListAny any) error {
	return nil
}

// BuildTaskData 构建任务数据的逻辑写在这里
func (b *soloCodeBusiness) BuildTaskData(ctx context.Context, task *longWorkModel.TbLongWorkTask, work *longWorkModel.TbLongWork) (err error) {

	// 读取任务目录下的work.json文件
	workFilePath := filepath.Join(task.LocalPath, config.WorkFileName)
	workJsonData, err := os.ReadFile(workFilePath)
	if err != nil {
		return fmt.Errorf("读取任务目录下的work.json文件失败 %s: %w", workFilePath, err)
	}
	var taskDataList []*SoloCoderTask
	if err := json.Unmarshal(workJsonData, &taskDataList); err != nil {
		return fmt.Errorf("解析工作文件 %s 失败, 请停止工作流并通知用户:\n %v", workFilePath, err)
	}

	list := make([]*SoloCoderTask, 0, len(taskDataList))
	for _i, taskData := range taskDataList {
		if taskData.TraeSessionID == "" {
			continue
		}
		logTraceFileName := filepath.Join(task.LocalPath, fmt.Sprintf("round_%d.log", _i+1))
		fileToken, err := UploadFile(ctx, logTraceFileName, task.RemoteTable.Token)
		if err != nil {
			return fmt.Errorf("上传日志轨迹文件 %s失败 %w", logTraceFileName, err)
		}
		taskData.LogTrace = fileToken

		list = append(list, taskData) // 插入任务数据
	}

	taskData := make(longWorkModel.TaskData, 0, len(list))
	for _, t := range list {
		recordId := t.RecordId
		t.RecordId = ""
		raw, _ := json.Marshal(t)
		taskData = append(taskData, longWorkModel.TaskDataItem{
			RecordId:   recordId,
			RawMessage: json.RawMessage(raw),
		})
	}
	task.Data = &taskData

	return nil
}
