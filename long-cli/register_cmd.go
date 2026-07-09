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
			return longCliWorkBiz.HelloBusiness.Hello(c.Context)
		},
	})

	command.AddCliCommand(&cli.Command{
		Name:  "long-work",
		Usage: "龙的工作相关操作",
		Subcommands: []*cli.Command{
			{
				Name:  "pull-work",
				Usage: "从远程同步工作资源目录",
				Action: func(c *cli.Context) error {
					return longCliWorkBiz.ResourceBusiness.PullWorkResource(c.Context, c.String("workHome"))
				},
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "workHome",
						Usage: "工作目录",
					},
				},
			},
			{
				Name:  "create-task",
				Usage: "创建任务",
				Action: func(c *cli.Context) error {
					return longCliWorkBiz.ResourceBusiness.CreateTask(c.Context, c.String("workHome"), c.Int64("taskId"))
				},
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "workHome",
						Usage: "工作目录",
					},
					&cli.IntFlag{
						Name:  "taskId",
						Usage: "任务ID",
					},
				},
			},
			{
				Name:  "delete-task",
				Usage: "删除任务",
				Action: func(c *cli.Context) error {
					return longCliWorkBiz.ResourceBusiness.DeleteTask(c.Context, c.String("workHome"), c.Int64("taskId"))
				},
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "workHome",
						Usage: "工作目录",
					},
					&cli.IntFlag{
						Name:  "taskId",
						Usage: "任务ID",
					},
				},
			},
			{
				Name:  "submit-task",
				Usage: "提交任务",
				Action: func(c *cli.Context) error {
					return longCliWorkBiz.ResourceBusiness.SubmitTask(c.Context, c.String("workHome"), c.Int64("taskId"), c.Int64("workId"), c.String("tableToken"), c.String("dataHash"), c.String("server"))
				},
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "workHome",
						Usage: "工作目录",
					},
					&cli.IntFlag{
						Name:  "taskId",
						Usage: "任务ID",
					},
					&cli.IntFlag{
						Name:  "workId",
						Usage: "工作ID",
					},
					&cli.StringFlag{
						Name:  "tableToken",
						Usage: "表格token",
					},
					&cli.StringFlag{
						Name:  "dataHash",
						Usage: "数据哈希值",
					},
					&cli.StringFlag{
						Name:  "server",
						Usage: "服务器地址",
					},
				},
			},
		},
	})

}
