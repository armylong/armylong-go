package main // 包名=目录名，适配internal/根目录

import (
	longCliBiz "github.com/armylong/armylong-go/internal/business/long_cli"
	longCliWorkBiz "github.com/armylong/armylong-go/internal/business/long_cli_work"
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

	command.AddCliCommand(&cli.Command{
		Name:  "hello",
		Usage: "打印hello world",
		Action: func(c *cli.Context) error {
			longCliWorkBiz.HelloBusiness.Hello(c.Context)
			return nil
		},
	})

	command.AddCliCommand(&cli.Command{
		Name:  "update-resource",
		Usage: "更新工作资源目录",
		Action: func(c *cli.Context) error {
			longCliWorkBiz.ResourceBusiness.UpdateWorkResource(c.Context, c.String("workHome"))
			return nil
		},
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  "workHome",
				Value: "",
				Usage: "工作目录",
			},
		},
	})

}
