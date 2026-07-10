package longcli

import (
	"path/filepath"

	libConf "github.com/armylong/go-library/service/conf"
)

const (
	LongCliHomeDirName = "long-cli"
	ConfigFileName     = ".config"
)

var HomeDirPath = filepath.Join(libConf.DataDir(), LongCliHomeDirName)
