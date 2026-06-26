package main

import (
	"github.com/armylong/go-library/service/command"
)

func main() {
	command.Go(func(command command.BaseCommand) {
		RegisterCmd(command)
	})
}
