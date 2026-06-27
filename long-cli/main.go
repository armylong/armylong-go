package main

import (
	"github.com/armylong/go-library/service/command"
)

// long-cli 主程序入口
func main() {
	command.Go(func(command command.BaseCommand) {
		RegisterCmd(command)
	})
}
