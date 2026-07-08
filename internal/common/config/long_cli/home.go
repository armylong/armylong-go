package longcli

import (
	"path/filepath"

	libConf "github.com/armylong/go-library/service/conf"
)

const (
	HomeDirName   = "long-cli"
	TokenFileName = ".token"
)

var HomeDirPath = filepath.Join(libConf.DataDir(), HomeDirName)

var TokenPath = filepath.Join(HomeDirPath, TokenFileName)
