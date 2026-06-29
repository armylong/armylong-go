package main

import (
	"github.com/armylong/go-library/service/command"
)

// long-cli主程序
func main() {
	command.Go(func(command command.BaseCommand) {
		RegisterCmd(command)
	})
}
