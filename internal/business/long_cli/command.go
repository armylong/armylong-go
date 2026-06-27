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
	ExitCodeNormal  = 0  // 正常退出
	ExitCodeUpdate  = 42 // 需要更新
	ExitCodeRestart = 43 // 需要重启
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
}

// shellInputData long_cli_shell_input 的 data 结构
type shellInputData struct {
	Input string `json:"input"` // 原始按键输入，直接写入pty
}

// resizeData long_cli_resize 的 data 结构
type resizeData struct {
	Cols uint16 `json:"cols"` // 列数
	Rows uint16 `json:"rows"` // 行数
}

// handleCommand 处理命令执行（一次性模式，返回退出码）
func (a *Agent) handleCommand(data json.RawMessage) {
	var cmd commandData
	if json.Unmarshal(data, &cmd) != nil {
		fmt.Printf("%s: [agent] 无效的命令数据: %s\n", time.Now().Format(time.DateTime), string(data))
		return
	}

	fmt.Printf("%s: [agent] 执行命令: %s (msg_id=%s)\n", time.Now().Format(time.DateTime), cmd.Command, cmd.MsgID)

	// 通过shell执行，支持alias、管道、重定向等
	cmdExec := exec.Command("bash", "-c", cmd.Command)
	fmt.Printf("%s: [agent] 执行命令: %s\n", time.Now().Format(time.DateTime), cmd.Command)

	// 获取输出管道
	stdout, _ := cmdExec.StdoutPipe()
	stderr, _ := cmdExec.StderrPipe()

	if err := cmdExec.Start(); err != nil {
		// 启动失败，发送结果
		a.sendResult(cmd.MsgID, 1, err.Error())
		fmt.Printf("%s: [agent] 启动失败: %v\n", time.Now().Format(time.DateTime), err)
		return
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
			a.sendResult(cmd.MsgID, 1, fullOutput+err.Error())
		}
	} else {
		a.sendResult(cmd.MsgID, 0, fullOutput)
	}
}

// handleShellInput 处理终端按键输入（持久shell模式，原始按键写入pty）
func (a *Agent) handleShellInput(data json.RawMessage) {
	var input shellInputData
	if json.Unmarshal(data, &input) != nil {
		fmt.Printf("[agent] 无效的shell输入数据: %s\n", string(data))
		return
	}

	// 延迟启动shell：收到第一条输入时才启动，确保前端已准备好接收prompt
	if a.shell == nil {
		a.startShell()
		// 空输入仅作为触发信号，不写入pty
		if input.Input == "" {
			return
		}
	}

	// shell已运行时，空输入发送回车触发新prompt显示（页面刷新场景）
	if input.Input == "" {
		input.Input = "\r"
	}

	// 写入shell输入
	if err := a.shell.WriteInput(input.Input); err != nil {
		fmt.Printf("%s: [agent] shell写入失败: %v\n", time.Now().Format(time.DateTime), err)
	}
}

// handleResize 处理终端窗口大小变更
func (a *Agent) handleResize(data json.RawMessage) {
	var resize resizeData
	if json.Unmarshal(data, &resize) != nil {
		fmt.Printf("%s: [agent] 无效的resize数据: %s\n", time.Now().Format(time.DateTime), string(data))
		return
	}

	if a.shell == nil {
		return
	}

	if err := a.shell.Resize(resize.Cols, resize.Rows); err != nil {
		fmt.Printf("[agent] resize失败: %v\n", err)
	}
}
