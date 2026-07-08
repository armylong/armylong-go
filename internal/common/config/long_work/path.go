package longwork

import (
	"os"
	"path/filepath"
)

const (
	SystemHome      = "works"    // 系统总目录名
	TaskHome        = "tasks"    // 任务目录名
	VersionFileName = ".version" // 版本文件名
)

// 系统总目录 绝对路径
var SystemHomePathAbs = filepath.Join(os.Getenv("HOME"), SystemHome)
