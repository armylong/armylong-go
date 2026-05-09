package cmd // 包名=目录名

import (
	"fmt"

	"github.com/urfave/cli/v2"
)

// DemoHandler demo命令执行逻辑
// go run main.go demo 张三 --sex=女
func DemoHandler(c *cli.Context) error {
	username := "匿名用户"
	if c.NArg() > 0 {
		username = c.Args().Get(0) // 获取位置参数
	}
	sex := c.String("sex")

	fmt.Printf("用户：%s\n", username)
	fmt.Printf("性别：%s\n", sex)

	return nil
}

func HelloHandler(c *cli.Context) error {
	id := c.String("id")
	fmt.Printf("ID：%s\n", id)
	return nil
}
