package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"

	"github.com/armylong/armylong-go/internal/common/config"
)

func main() {
	server := flag.String("server", "localhost", "服务端地址")
	token := flag.String("token", "", "认证token")
	flag.Parse()

	if *token == "" {
		fmt.Println("缺少token参数，用法: long-cli -server localhost:8080 -token xxx")
		os.Exit(1)
	}

	agent := &Agent{
		server:  *server,
		token:   *token,
		os:      runtime.GOOS,
		arch:    runtime.GOARCH,
		version: config.LongCliLatestVersion(),
	}

	// 注册消息处理函数
	agent.RegisterHandler(config.WsTypeLongCliCommand, agent.handleCommand)
	agent.RegisterHandler(config.WsTypeLongCliShellInput, agent.handleShellInput)
	agent.RegisterHandler(config.WsTypeLongCliResize, agent.handleResize)
	agent.RegisterHandler(config.WsTypeLongCliUpdate, agent.handleUpdate)

	agent.Run()
}
