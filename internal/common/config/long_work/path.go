package longwork

import (
	"fmt"
	"os"
)

const (
	SystemDirName   = "works"
	VersionFileName = ".version" // 版本文件名
)

// 系统相对路径
var SystemPathRel = fmt.Sprintf("~/%s", SystemDirName)

// 系统绝对路径
var SystemPathAbs = fmt.Sprintf("%s/%s", os.Getenv("HOME"), SystemDirName)
