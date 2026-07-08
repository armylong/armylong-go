package longwork

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	SystemHome      = "works"    // 系统总目录名
	TaskHome        = "tasks"    // 任务目录名
	VersionFileName = ".version" // 版本文件名
)

// 系统总目录 绝对路径
var SystemHomePathAbs = filepath.Join(os.Getenv("HOME"), SystemHome)

// 获取任务目录路径
func GetTaskHomePath(workHome string, taskId int64) string {
	return filepath.Join(SystemHomePathAbs, workHome, TaskHome, fmt.Sprintf("task_%s_%d", time.Now().Format("20060102"), taskId))
}
