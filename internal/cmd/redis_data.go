package cmd

import (
	"fmt"

	"github.com/armylong/armylong-go/internal/common/webcache"
	"github.com/urfave/cli/v2"
)

// 查询Redis缓存数据
func GetRedisData(c *cli.Context) error {
	ctx := c.Context

	cacheKey := c.Args().Get(0)

	cacheValue, _ := webcache.RedisClient.Get(ctx, cacheKey).Result()

	fmt.Printf("cache_key: %s, cache_value: %s\n", cacheKey, cacheValue)
	return nil
}
