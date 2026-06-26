package main // 包名=目录名，适配internal/根目录

import (
	longCliBiz "github.com/armylong/armylong-go/internal/business/long_cli"
	"github.com/armylong/go-library/service/command"
	"github.com/urfave/cli/v2"
)

// RegisterCmd 集中注册所有子命令（修正所有Cli语法错误）
func RegisterCmd(command command.BaseCommand) {

	command.AddCliCommand(&cli.Command{
		Name:  "agent",
		Usage: "启动龙的CLI Agent",
		Action: func(c *cli.Context) error {
			longCliBiz.RunAgent(c.String("server"), c.String("token"))
			return nil
		},
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  "server",
				Value: "localhost",
				Usage: "服务端地址",
			},
			&cli.StringFlag{
				Name:  "token",
				Usage: "认证token",
			},
		},
	})

}
