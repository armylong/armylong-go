package internal

import (
	"context"
	"fmt"
	"time"

	longWorkBiz "github.com/armylong/armylong-go/internal/business/long_work"
	"github.com/armylong/armylong-go/internal/common/webcache"
	"github.com/armylong/go-library/service/application"
	"github.com/go-co-op/gocron/v2"
)

var scheduler gocron.Scheduler

// registerSchedule 初始化定时任务
func registerSchedule() {
	s, err := gocron.NewScheduler(
		gocron.WithGlobalJobOptions(gocron.WithSingletonMode(gocron.LimitModeReschedule)),
		gocron.WithDistributedLocker(&scheduleLocker{}),
	)
	if err != nil {
		fmt.Println("初始化定时任务失败:", err)
		return
	}

	// TODO: 在这里添加定时任务
	// 示例：每天凌晨2点执行
	// _, _ = s.NewJob(
	// 	gocron.CronJob("0 2 * * *", false),
	// 	gocron.NewTask(func(ctx context.Context) {
	// 		// 业务逻辑
	// 	}, context.Background()),
	// )

	// 每分钟刷新任务状态
	_, _ = s.NewJob(gocron.CronJob("* * * * *", false), gocron.NewTask(longWorkBiz.TaskBusiness.UpdateTaskStatus, int64(0), int64(0)))

	s.Start()
	scheduler = s

	// 优雅退出
	application.OnExit(func() {
		_ = scheduler.Shutdown()
	})
}

// ========== 分布式锁 ==========

type scheduleLocker struct{}

func (s scheduleLocker) Lock(ctx context.Context, key string) (gocron.Lock, error) {
	redisKey := "gocronlock:" + key
	now := time.Now()
	ttl := time.Hour

	if webcache.RedisClient == nil {
		return nil, fmt.Errorf("redis客户端未初始化")
	}
	res := webcache.RedisClient.SetNX(ctx, redisKey, now.Format(time.DateTime), ttl)
	if err := res.Err(); err != nil {
		return nil, err
	}
	if !res.Val() {
		return nil, fmt.Errorf("未获取到cron锁: %s", redisKey)
	}
	return &scheduleLock{redisKey: redisKey, expireTime: now.Add(ttl)}, nil
}

type scheduleLock struct {
	redisKey   string
	expireTime time.Time
}

func (s scheduleLock) Unlock(ctx context.Context) error {
	if webcache.RedisClient == nil {
		return nil
	}
	// 锁已过期，不处理
	if time.Now().After(s.expireTime) {
		return nil
	}
	// 快过期时延长500ms，防止并发重复执行
	if s.expireTime.Sub(time.Now()) <= 500*time.Millisecond {
		webcache.RedisClient.Expire(ctx, s.redisKey, 500*time.Millisecond)
	} else {
		webcache.RedisClient.Del(ctx, s.redisKey)
	}
	return nil
}
