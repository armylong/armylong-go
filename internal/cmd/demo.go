package cmd

import (
	"fmt"

	"github.com/urfave/cli/v2"
)

// demo示例命令
func DemoHandler(c *cli.Context) error {
	username := "匿名用户"
	if c.NArg() > 0 {
		username = c.Args().Get(0)
	}
	sex := c.String("sex")

	fmt.Printf("用户：%s\n", username)
	fmt.Printf("性别：%s\n", sex)

	return nil
}

// hello示例命令
func HelloHandler(c *cli.Context) error {
	id := c.String("id")
	fmt.Printf("ID：%s\n", id)
	return nil
}
