package demo

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	confLibrary "github.com/armylong/go-library/service/conf"
)

func TestDemoBusiness_SetMessage(t *testing.T) {
	res, err := DemoBusiness.SetMessage(context.Background(), "longlonglong2")
	fmt.Println(res, err)
}

func TestDemoBusiness_GetMessage(t *testing.T) {
	res, err := DemoBusiness.GetMessage(context.Background())
	fmt.Println(res, err)
}

func TestDemoBusiness_GetMessageList(t *testing.T) {
	gaoDeMapKey := confLibrary.GetString("gaode-map-ppz-web.key")
	fmt.Println(gaoDeMapKey)
}

func TestDemoBusiness_test1(t *testing.T) {

	var (
		sum int64
		mu  sync.Mutex
		g   sync.WaitGroup
	)

	for i := 1; i <= 100; i++ {
		g.Add(1)
		go func(i int) {
			defer g.Done()
			defer mu.Unlock()
			mu.Lock()
			sum += int64(i)
		}(i)
	}
	g.Wait()

	fmt.Println(sum)
}

func TestDemoBusiness_test2(t *testing.T) {
	ch := make(chan int, 3) // 带缓冲，容量3
	done := make(chan int)

	go func(c chan int) {
		done <- consumer(c)
	}(ch)

	for i := 1; i <= 100; i++ {
		ch <- i
	}
	close(ch)

	fmt.Println(<-done)
}

func TestDemoBusiness_test3(t *testing.T) {
	ch := make(chan int, 3) // 带缓冲，容量3
	done := make(chan int)

	go func() {
		done <- consumer(ch)
	}()

	for i := 1; i <= 100; i++ {
		ch <- i
	}
	close(ch)

	select {
	case <-time.After(time.Second):
		fmt.Println("timeout")
	case sum := <-done:
		fmt.Println(sum)
	}
}

func consumer(c chan int) int {
	sum := int(0)
	for {
		v, ok := <-c
		if !ok {
			break
		}
		sum += v
	}
	return sum
}

func TestDemoBusiness_test4(t *testing.T) {
	ch := make(chan int)
	done := make(chan int)

	var sum int

	go func() {
		for v := range ch {
			sum += v
		}
		done <- sum
	}()

	for i := 1; i <= 100; i++ {
		ch <- i
	}
	close(ch)

	fmt.Println(<-done)
}

func TestDemoBusiness_test5(t *testing.T) {
	taskCh := make(chan int)      // 任务通道：生产者往里塞活儿
	stopCh := make(chan struct{}) // 停止信号：关闭即叫停

	// 生产者：发5个任务
	go func() {
		for i := 1; i <= 5; i++ {
			taskCh <- i
		}
		// 注意：这里故意不 close(taskCh)，taskCh 是"持续营业"的语义
	}()

	// 计时员：1秒后拉闸
	go func() {
		time.Sleep(time.Second)
		close(stopCh)
	}()

	// worker：同时竖起两只耳朵
	for {
		select {
		case task := <-taskCh:
			fmt.Println("处理任务", task)
		case <-stopCh:
			fmt.Println("收到停止信号，收工")
			return
		}
	}
}

func TestDemoBusiness_test6(t *testing.T) {
	taskCh := make(chan int, 100) // 任务通道：生产者往里塞活儿
	stopCh := make(chan struct{}) // 停止信号：关闭即叫停

	go func() {
		defer close(taskCh)
		for i := 1; i <= 10; i++ {
			fmt.Println("生产任务", i)
			taskCh <- i
		}
		time.Sleep(time.Second * 10)
		close(stopCh)
	}()

	for {
		select {
		case task := <-taskCh:
			time.Sleep(time.Millisecond * 100)
			fmt.Println("处理任务", task)
		case <-stopCh:
			fmt.Println("收到停止信号，收工")
			return
		}
	}

}
