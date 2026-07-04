package long_cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"sync"
	"time"
)

// 退出码约定
const (
	CommandExitCodeSuccess = 0 // 命令执行成功
	CommandExitCodeFailed  = 1 // 命令执行失败（启动失败、crash等）
)

// scanLines 读取 io.Reader，逐行写入 channel（一次性命令模式使用）
func scanLines(r io.Reader, ch chan<- string) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		ch <- scanner.Text()
	}
}

// commandData long_cli_command 的 data 结构
type commandData struct {
	MsgID   string `json:"msg_id"`
	Command string `json:"command"` // 完整命令字符串，如 "ls -l /tmp"
	Timeout int    `json:"timeout"` // 超时秒数，0=不限时
}

// handleCommand 处理命令执行（一次性模式，返回退出码）
func (a *Agent) handleCommand(data json.RawMessage) {
	var cmd commandData
	if json.Unmarshal(data, &cmd) != nil {
		fmt.Printf("%s: [agent] 无效的命令数据: %s\n", time.Now().Format(time.DateTime), string(data))
		return
	}

	// 通过shell执行，支持alias、管道、重定向等
	cmdExec := exec.Command(getDefaultShell(), "-i", "-c", cmd.Command)
	fmt.Printf("%s: [agent] 执行命令: %s (msg_id=%s)\n", time.Now().Format(time.DateTime), cmd.Command, cmd.MsgID)

	// 获取输出管道
	stdout, _ := cmdExec.StdoutPipe()
	stderr, _ := cmdExec.StderrPipe()

	if err := cmdExec.Start(); err != nil {
		// 启动失败，发送结果
		a.sendResult(cmd.MsgID, 1, err.Error())
		fmt.Printf("%s: [agent] 启动失败: %v\n", time.Now().Format(time.DateTime), err)
		return
	}

	// 超时控制
	if cmd.Timeout > 0 {
		time.AfterFunc(time.Duration(cmd.Timeout)*time.Second, func() {
			cmdExec.Process.Kill()
		})
	}

	// 并发读取stdout和stderr
	ch := make(chan string, 64)
	var wg sync.WaitGroup
	wg.Add(2)

	// 并发读stdout
	go func() {
		defer wg.Done()
		scanLines(stdout, ch)
	}()
	// 并发读stderr
	go func() {
		defer wg.Done()
		scanLines(stderr, ch)
	}()

	// 等两个reader都读完，关闭channel
	go func() {
		wg.Wait()
		close(ch)
	}()

	// 实时读取输出并回传
	var fullOutput string
	for line := range ch {
		fullOutput += line + "\n"
		a.sendOutput(cmd.MsgID, line)
	}

	// 等待命令完成
	if err := cmdExec.Wait(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			a.sendResult(cmd.MsgID, exitErr.ExitCode(), fullOutput)
		} else {
			a.sendResult(cmd.MsgID, CommandExitCodeFailed, fullOutput+err.Error())
		}
	} else {
		a.sendResult(cmd.MsgID, CommandExitCodeSuccess, fullOutput)
	}
}
