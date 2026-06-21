package work

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type workBusiness struct{}

var WorkBusiness = &workBusiness{}

// 生成任务id
func (w *workBusiness) GenerateTaskId(ctx context.Context) string {

	// task_月日_时分秒(前导零)
	taskId := fmt.Sprintf("task_%s_%s", time.Now().Format("0102"), time.Now().Format("150405"))

	return taskId

}

// 新建任务目录
func (w *workBusiness) CreateTaskDir(ctx context.Context, workDir string) (string, error) {

	taskId := w.GenerateTaskId(ctx)
	taskDir := filepath.Join(workDir, taskId)

	// 新建目录
	if err := os.MkdirAll(taskDir, 0755); err != nil {
		return "", fmt.Errorf("新建任务目录失败: %v", err)
	}
	fmt.Printf("新建任务目录成功: %s\n", taskDir)

	return taskId, nil
}
