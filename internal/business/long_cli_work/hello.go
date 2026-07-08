package longcliwork

import (
	"context"
	"fmt"
	"os"

	longcliConfig "github.com/armylong/armylong-go/internal/common/config/long_cli"
)

type helloBusiness struct{}

var HelloBusiness = &helloBusiness{}

func (b *helloBusiness) Hello(ctx context.Context) error {

	token, err := b.GetToken(ctx)
	if err != nil {
		return err
	}

	// 测试用例
	// 打印hello world
	println("hello world, token: " + token)

	return nil
}

// 获取本地token
func (b *helloBusiness) GetToken(ctx context.Context) (string, error) {
	if _, err := os.Stat(longcliConfig.TokenPath); os.IsNotExist(err) {
		return "", fmt.Errorf("token文件不存在: %s", longcliConfig.TokenPath)
	}

	token, err := os.ReadFile(longcliConfig.TokenPath)
	if err != nil {
		return "", err
	}

	return string(token), nil
}
