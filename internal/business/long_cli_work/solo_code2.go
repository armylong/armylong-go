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

// GetTaskData 获取任务数据的逻辑写在这里
func (b *soloCodeBusiness) GetTaskData(ctx context.Context, task *longWorkModel.TbLongWorkTask, work *longWorkModel.TbLongWork) (ret json.RawMessage, err error) {

	// 任务对应的本地资源目录
	if task.LocalPath == "" {
		return nil, fmt.Errorf("任务目录不能为空")
	}

	type SoloCoderTask struct {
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

	// 读取任务目录下的work.json文件
	workFilePath := filepath.Join(task.LocalPath, config.WorkFileName)
	workJsonData, err := os.ReadFile(workFilePath)
	if err != nil {
		return nil, fmt.Errorf("读取任务目录下的work.json文件失败 %s: %w", workFilePath, err)
	}
	var taskDataList []*SoloCoderTask
	if err := json.Unmarshal(workJsonData, &taskDataList); err != nil {
		return nil, fmt.Errorf("解析工作文件 %s 失败, 请停止工作流并通知用户:\n %v", workFilePath, err)
	}

	var filtered []*SoloCoderTask
	for _i, taskData := range taskDataList {
		if taskData.TraeSessionID != "" {
			filtered = append(filtered, taskData)
			logTraceFileName := filepath.Join(task.LocalPath, fmt.Sprintf("round_%d.log", _i+1))
			fileToken, err := UploadFile(ctx, logTraceFileName, task.RemoteTable.Token)
			if err != nil {
				return nil, fmt.Errorf("上传日志轨迹文件 %s失败 %w", logTraceFileName, err)
			}
			taskData.LogTrace = fileToken
		}
	}
	taskDataList = filtered

	ret, err = json.Marshal(taskDataList)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(ret), nil
}
