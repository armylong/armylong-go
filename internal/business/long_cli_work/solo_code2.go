package longcliwork

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/armylong/armylong-go/internal/common/config"
	longworkConfig "github.com/armylong/armylong-go/internal/common/config/long_work"
)

type soloCodeBusiness struct{}

var SoloCodeBusiness = &soloCodeBusiness{}

func init() {
	RegisterWorkHandler("solo-coder2", SoloCodeBusiness)
}

func (b *soloCodeBusiness) CreateTask(ctx context.Context, workHome string, taskId int64) error {
	return nil
}

func (b *soloCodeBusiness) DeleteTask(ctx context.Context, workHome string, taskId int64) error {
	return nil
}

// GetHashFiles 返回参与 hash 计算的文件列表（work.json + round_*.log）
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

func (b *soloCodeBusiness) SubmitTask(ctx context.Context, workHome string, taskId int64, workId int64, tableToken, server string) error {

	// 任务对应的本地资源目录
	taskHome := longworkConfig.GetTaskHomePath(workHome, taskId)
	if taskHome == "" {
		return fmt.Errorf("任务目录不能为空")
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
	workFilePath := filepath.Join(taskHome, config.WorkFileName)
	workJsonData, err := os.ReadFile(workFilePath)
	if err != nil {
		return fmt.Errorf("读取任务目录下的work.json文件失败 %s: %w", workFilePath, err)
	}
	var taskList []*SoloCoderTask
	if err := json.Unmarshal(workJsonData, &taskList); err != nil {
		return fmt.Errorf("解析工作文件 %s 失败, 请停止工作流并通知用户:\n %v", workFilePath, err)
	}

	var filtered []*SoloCoderTask
	for _i, task := range taskList {
		if task.TraeSessionID != "" {
			filtered = append(filtered, task)
			logTraceFileName := filepath.Join(taskHome, fmt.Sprintf("round_%d.log", _i+1))
			fileToken, err := UploadFile(ctx, logTraceFileName, tableToken, server)
			if err != nil {
				return fmt.Errorf("上传日志轨迹文件 %s失败 %w", logTraceFileName, err)
			}
			task.LogTrace = fileToken
		}
	}
	taskList = filtered

	// 序列化任务数据
	dataBytes, err := json.Marshal(taskList)
	if err != nil {
		return fmt.Errorf("序列化任务数据失败: %w", err)
	}

	// 计算数据哈希
	dataHash := fmt.Sprintf("%x", md5.Sum(dataBytes))

	// 提交到服务器
	submitBody := map[string]interface{}{
		"task_id":   taskId,
		"work_id":   workId,
		"data_hash": dataHash,
		"data":      taskList,
	}

	fmt.Printf("提交任务数据到服务器 (task_id=%d, work_id=%d, %d条记录)...\n", taskId, workId, len(taskList))

	_, err = RequestAPI(server, "/long_work/submitTask", submitBody)
	if err != nil {
		return fmt.Errorf("提交任务数据失败: %w", err)
	}

	fmt.Println("提交成功")
	return nil
}
