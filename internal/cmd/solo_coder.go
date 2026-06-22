package cmd

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"encoding/json"

	feishuBiz "github.com/armylong/armylong-go/internal/business/feishu"
	feishuDriveBusiness "github.com/armylong/armylong-go/internal/business/feishu/cloud_file"
	workBusiness "github.com/armylong/armylong-go/internal/business/work"
	"github.com/armylong/armylong-go/internal/common/config"
	configWork "github.com/armylong/armylong-go/internal/common/config"
	feishuCs "github.com/armylong/armylong-go/internal/cs/feishu"
	libraryUtils "github.com/armylong/go-library/utils"
	larkbitable "github.com/larksuite/oapi-sdk-go/v3/service/bitable/v1"
	"github.com/urfave/cli/v2"
)

var SoloCoderWorkHome string
var SoloCoderWorkPath string

const (
	// SoloCoderFeishuDocAppToken = `HO1Kb3JQpa9e0WsHhQ0c2dpLnYb`  // 0508期
	// SoloCoderFeishuDocTableId  = `tblfVRXx3qotQ4mO`  // 0508期
	SoloCoderFeishuDocViewId   = `vewKdKoVia`                  // 0508期
	SoloCoderFeishuDocAppToken = `NVLabI2piaNiVHsn6GYchYlmnRt` // 0601期
	SoloCoderFeishuDocTableId  = `tblONK81uEWGM2jF`            // 0601期

)

var SoloCoderTaskRoundList = []string{
	"第一轮",
	"第二轮",
	"第三轮",
	"第四轮",
	"第五轮",
}

var SoloCoderTaskTypeList = []string{
	"Bug修复",
	"0-1代码生成",
	"Feature迭代",
	"代码重构",
	"工程化",
	"代码测试",
}

var SoloCoderTaskBusinessDomainList = []string{
	"纯后端API服务",
	"Web前端",
	"全栈Web应用",
	"游戏开发",
	"数据分析与可视化",
	"3D/交互可视化",
	"AI/ML应用",
	"科学计算",
	"命令行工具",
}

var SoloCoderTaskModifyScopeList = []string{
	"单文件",
	"模块内多文件",
	"跨模块多文件",
	"跨系统多模块",
}

var SoloCoderTaskIsCompletedList = []string{
	"完成了任务",
	"未完成任务",
}

var SoloCoderTaskIsSatisfiedList = []string{
	"满意",
	"不满意",
}

var SoloCoderTaskGithubURL = "https://github.com/armylong/solo-coder"

var SoloCoderBaseRepoURL = "git@github.com:armylong/solo-coder2.git"

var projectRulesContent = "# 质检规则\n\n***每一轮的质检都要严格按照工作流的步骤执行: `%s/工作流.md` (经常会更新,每次质检都要重新查看)***"

type SoloCoderTask struct {
	TraeSessionID    string `json:"Trae Session ID"`
	Round            string `json:"轮次,omitempty"`
	UserPrompt       string `json:"User Prompt,omitempty"`
	TaskType         string `json:"任务类型,omitempty"`
	BusinessDomain   string `json:"业务领域,omitempty"`
	ModifyScope      string `json:"修改范围"`
	IsCompleted      string `json:"任务是否完成"`
	IsSatisfied      string `json:"产物及过程是否满意"`
	DissatisfyReason string `json:"不满意原因"`
	GithubURL        string `json:"github地址,omitempty"`
	CommitID         string `json:"commit id,omitempty"`
	BranchOrFolder   string `json:"分支/文件夹,omitempty"`
	LogTrace         string `json:"日志轨迹,omitempty"`
	// Screenshots      string `json:"截图(userprompt附件/产物/运行结果/对话),omitempty"`
	Screenshots string `json:"截图（userprompt附件/产物/运行结果/对话）,omitempty"`
}

func init() {
	userHomeDir, _ := os.UserHomeDir()
	SoloCoderWorkHome = filepath.Join(userHomeDir, "works", "solo-coder")
	SoloCoderWorkPath = filepath.Join(SoloCoderWorkHome, "works")
	projectRulesContent = fmt.Sprintf(projectRulesContent, SoloCoderWorkHome)
}

// solo coder会话命令（开发中）
func SoloCoderSessionHandler(c *cli.Context) error {
	id := c.String("id")
	if id == "" {
		return fmt.Errorf("题目ID不能为空")
	}

	// /Users/zhangzelong/Library/Application Support/Trae CN/User/workspaceStorage/

	// _, err := sqlite.DB.DB().Exec(sql)
	// if err != nil {
	// 	return fmt.Errorf("sqlite exec error: %v", err)
	// }

	return nil
}

// 新建任务
func SoloCoderNewTaskHandler(c *cli.Context) error {

	ctx := c.Context

	// 新建任务目录 ---------------------------------------------------------------------------------
	taskId, err := workBusiness.WorkBusiness.CreateTaskDir(ctx, SoloCoderWorkPath)
	if err != nil {
		return err
	}
	taskDir := filepath.Join(SoloCoderWorkPath, taskId)

	// 构建repo仓库 ---------------------------------------------------------------------------------
	// 拉取base仓库代码
	repoDir := filepath.Join(taskDir, "repo")
	cmd := exec.Command("sh", "-c", fmt.Sprintf(
		"git clone %s %s",
		SoloCoderBaseRepoURL, repoDir,
	))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("拉取仓库失败: %v", err)
	}
	fmt.Printf("拉取仓库成功: %s\n", repoDir)

	// 删除.git目录
	if err := os.RemoveAll(filepath.Join(repoDir, ".git")); err != nil {
		return fmt.Errorf("删除.git目录失败: %v", err)
	}
	fmt.Printf("删除.git目录成功: %s\n", repoDir)

	// 初始化git仓库: git init && git add . && git commit -am init
	cmd = exec.Command("sh", "-c", "git init && git add . && git commit -am init")
	cmd.Dir = repoDir
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git init 失败: %v, output: %s", err, string(output))
	}
	fmt.Printf("git仓库初始化 成功: %s\n", repoDir)

	// 推送本地仓库到github: gh repo create [projectName] --public --source=. --push
	newRepoName := fmt.Sprintf("solo-coder-%s", taskId)
	cmd = exec.Command("sh", "-c", fmt.Sprintf(
		"gh repo create %s --public --source=. --push",
		newRepoName,
	))
	cmd.Dir = repoDir
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("gh repo create 失败: %v, output: %s", err, string(output))
	}
	fmt.Printf("gh repo create 成功: %s\n", repoDir)

	newRepoURL := fmt.Sprintf("https://github.com/armylong/%s", newRepoName)
	fmt.Printf("新仓库地址: %s\n", newRepoURL)

	// 新建round[1-5].md文件 + round[1-5].log文件 ---------------------------------------------------------------------------------
	for i := 1; i <= 5; i++ {
		promptFile := filepath.Join(taskDir, fmt.Sprintf("round_%d.md", i))
		if err := os.WriteFile(promptFile, []byte(""), 0644); err != nil {
			return fmt.Errorf("新建round_%d.md文件失败: %v", i, err)
		}
		logFile := filepath.Join(taskDir, fmt.Sprintf("round_%d.log", i))
		if err := os.WriteFile(logFile, []byte(""), 0644); err != nil {
			return fmt.Errorf("新建round_%d.log文件失败: %v", i, err)
		}
		// workField := filepath.Join(taskDir, fmt.Sprintf("prompt_%d.json", i))
		// workData := SoloCoderTask{
		// 	TraeSessionID:    "",
		// 	ModifyScope:      "",
		// 	IsCompleted:      "",
		// 	IsSatisfied:      "",
		// 	DissatisfyReason: "",
		// }
		// // 美化版json
		// jsonStr, err := json.MarshalIndent(workData, "", "  ")
		// if err != nil {
		// 	return fmt.Errorf("json.MarshalIndent 失败: %v", err)
		// }
		// if err := os.WriteFile(workField, jsonStr, 0644); err != nil {
		// 	return fmt.Errorf("新建work_%d.json文件失败: %v", i, err)
		// }
	}

	// 新建work.json文件 ---------------------------------------------------------------------------------
	workDataList := make([]*SoloCoderTask, 5)
	for i := 0; i < 5; i++ {
		workDataList[i] = &SoloCoderTask{
			TraeSessionID:    "",
			ModifyScope:      "",
			IsCompleted:      "",
			IsSatisfied:      "",
			DissatisfyReason: "",
		}
	}
	// 美化版json
	jsonStr, err := json.MarshalIndent(workDataList, "", "  ")
	if err != nil {
		return fmt.Errorf("json.MarshalIndent 失败: %v", err)
	}

	// 新建work.json文件
	if err := os.WriteFile(filepath.Join(taskDir, configWork.WorkFileName), jsonStr, 0644); err != nil {
		return fmt.Errorf("新建work.json文件失败: %v", err)
	}

	// 新建.trae/rules/目录, 并新建.trae/rules/project_rules.md文件, 内容写入"项目规则"
	if err := os.MkdirAll(filepath.Join(taskDir, ".trae/rules"), 0755); err != nil {
		return fmt.Errorf("新建目录失败: %v, taskDir: %s", err, taskDir)
	}
	if err := os.WriteFile(filepath.Join(taskDir, ".trae/rules/project_rules.md"), []byte(projectRulesContent), 0644); err != nil {
		return fmt.Errorf("写入.trae/rules/project_rules.md文件失败: %v, taskDir: %s", err, taskDir)
	}
	fmt.Printf(".trae/rules/project_rules.md文件写入成功: %s\n", filepath.Join(taskDir, ".trae/rules/project_rules.md"))

	return nil
}

// 运行任务
func SoloCoderRunTaskHandler(c *cli.Context) error {
	taskId := c.String("task_id")
	if taskId == "" {
		return fmt.Errorf("任务ID不能为空")
	}
	fmt.Printf("任务ID: %s\n", taskId)
	taskDir := filepath.Join(SoloCoderWorkPath, taskId)
	repoDir := filepath.Join(taskDir, "repo")
	workFile := filepath.Join(taskDir, configWork.WorkFileName)
	workJsonData, err := os.ReadFile(workFile)
	if err != nil {
		return fmt.Errorf("读取工作文件 %s 失败, 请停止工作流并通知用户:\n %v", workFile, err)
	}
	var taskList []*SoloCoderTask
	if err := json.Unmarshal(workJsonData, &taskList); err != nil {
		return fmt.Errorf("解析工作文件 %s 失败, 请停止工作流并通知用户:\n %v", workFile, err)
	}
	// 确定当前轮次
	nowRound := 0
	for i := 0; i < 5; i++ {
		round := i + 1
		roundFile := filepath.Join(taskDir, fmt.Sprintf("round_%d.md", round))
		promptContent, err := os.ReadFile(roundFile)
		if err != nil {
			return fmt.Errorf("读取round_%d.md文件失败: %v", round, err)
		}
		if string(promptContent) != "" {
			nowRound = round
		} else {
			break
		}
	}
	fmt.Printf("当前轮次: %d\n---\n", nowRound)
	fmt.Printf("正在作业请耐心等待...\n---\n")

	forCount := 0
	for {
		forCount++
		time.Sleep(time.Second * 3)
		// patch
		// 等待输出 session_id
		workFilePath := filepath.Join(taskDir, configWork.WorkFileName)
		workJsonData, err := os.ReadFile(workFilePath)
		if err != nil {
			return fmt.Errorf("读取工作文件 %s 失败, 请停止工作流并通知用户:\n %v", workFilePath, err)
		}
		var taskList []*SoloCoderTask
		if err := json.Unmarshal(workJsonData, &taskList); err != nil {
			return fmt.Errorf("解析工作文件 %s 失败, 请停止工作流并通知用户:\n %v", workFilePath, err)
		}
		task := taskList[nowRound-1]
		if task.TraeSessionID == "" {
			fmt.Printf("正在等待输出session_id, 请耐心等待...\n")
			continue
		}
		if forCount == 1 {
			fmt.Printf("- session_id已生成: %s\n", task.TraeSessionID)
		}

		// 等待输出 log
		logFilePath := filepath.Join(taskDir, fmt.Sprintf("round_%d.log", nowRound))
		logContent, err := os.ReadFile(logFilePath)
		if err != nil {
			return fmt.Errorf("读取round_%d.log文件失败, 请停止工作流并通知用户:\n: %v", nowRound, err)
		}
		if string(logContent) == "" {
			fmt.Printf("正在等待第%d轮作业输出log, 请耐心等待...\n", nowRound)
			continue
		}
		if forCount == 1 {
			fmt.Printf("- log文件已生成: %s\n", logFilePath)
		}

		// 如果不存在diff文件, 则生成diff文件
		diffFilePath := filepath.Join(taskDir, fmt.Sprintf("round_%d.diff", nowRound))
		if _, err := os.Stat(diffFilePath); os.IsNotExist(err) {
			cmd := exec.Command("sh", "-c", fmt.Sprintf(
				"git add -A && git diff --cached > %s",
				diffFilePath,
			))
			cmd.Dir = repoDir
			if output, err := cmd.CombinedOutput(); err != nil {
				return fmt.Errorf("git diff --cached 失败, 请停止工作流并通知用户:\n %v, output: %s", err, string(output))
			}
			// 读取diff文件内容
			diffContent, err := os.ReadFile(diffFilePath)
			if err != nil {
				return fmt.Errorf("读取diff文件 %s 失败, 请停止工作流并通知用户:\n %v", diffFilePath, err)
			}
			if string(diffContent) == "" {
				return fmt.Errorf("diff文件为空, 请通知用户检查代码是否更新\n")
			} else {
				fmt.Printf("- diff文件已生成: %s\n", diffFilePath)
			}
		} else if forCount == 1 {
			fmt.Printf("- diff文件已存在: %s\n", diffFilePath)
		}

		// 如果不存在commit_id, 则提交并输出 commit_id
		if task.CommitID == "" {
			cmd := exec.Command("sh", "-c", fmt.Sprintf(
				"git commit -am round_%d && git push origin main",
				nowRound,
			))
			cmd.Dir = repoDir
			if output, err := cmd.CombinedOutput(); err != nil {
				return fmt.Errorf("git commit 失败, 请停止工作流并通知用户\n: %v, output: %s", err, string(output))
			}
			// 获取长 commit ID
			cmd = exec.Command("git", "rev-parse", "HEAD")
			cmd.Dir = repoDir
			output, err := cmd.CombinedOutput()
			if err != nil {
				return fmt.Errorf("获取commit ID 失败, 请停止工作流并通知用户\n: %v, output: %s", err, string(output))
			}
			task.CommitID = strings.TrimSpace(string(output))
			// 将任务列表回写入文件
			taskListBytes, err := json.MarshalIndent(taskList, "", "  ")
			if err != nil {
				return fmt.Errorf("序列化任务列表失败, 请停止工作流并通知用户\n: %v", err)
			}
			if err := os.WriteFile(workFilePath, taskListBytes, 0644); err != nil {
				return fmt.Errorf("写入工作文件 %s 失败, 请停止工作流并通知用户\n: %v", workFilePath, err)
			}
			fmt.Printf("- 提交commit_id: %s\n", task.CommitID)
		} else if forCount == 1 {
			fmt.Printf("- commit_id已存在: %s\n", task.CommitID)
		}

		fmt.Printf("---\n")
		fmt.Printf("第%d轮次作业完成, 请开始本轮次的质检\n", nowRound)
		break
	}

	return nil
}

// 提交任务数据
func SoloCoderUploadTaskHandler(c *cli.Context) error {
	ctx := c.Context
	config.SyncEnvFromRedis()

	taskId := c.String("task_id")
	if taskId == "" {
		return fmt.Errorf("任务ID不能为空")
	}
	fmt.Printf("任务ID: %s\n", taskId)
	taskDir := filepath.Join(SoloCoderWorkPath, taskId)
	workFile := filepath.Join(taskDir, configWork.WorkFileName)
	workJsonData, err := os.ReadFile(workFile)
	if err != nil {
		return fmt.Errorf("读取工作文件 %s 失败, 请停止工作流并通知用户:\n %v", workFile, err)
	}
	var taskList []*SoloCoderTask
	if err := json.Unmarshal(workJsonData, &taskList); err != nil {
		return fmt.Errorf("解析工作文件 %s 失败, 请停止工作流并通知用户:\n %v", workFile, err)
	}
	repoURL := fmt.Sprintf("https://github.com/armylong/solo-coder-%s", taskId)
	for i, task := range taskList {
		round := i + 1
		switch i {
		case 0:
			task.Round = "第一轮"
		case 1:
			task.Round = "第二轮"
		case 2:
			task.Round = "第三轮"
		case 3:
			task.Round = "第四轮"
		case 4:
			task.Round = "第五轮"
		}
		task.TaskType = "Feature迭代"
		task.BusinessDomain = "纯后端API服务"
		task.GithubURL = repoURL
		task.BranchOrFolder = "分支: main"

		mdFilePath := filepath.Join(taskDir, fmt.Sprintf("round_%d.md", round))
		mdContent, err := os.ReadFile(mdFilePath)
		if err != nil {
			return fmt.Errorf("读取round_%d.md文件失败, 请停止工作流并通知用户:\n: %v", round, err)
		}
		task.UserPrompt = string(mdContent)

		logFilePath := filepath.Join(taskDir, fmt.Sprintf("round_%d.log", round))
		logContent, err := os.ReadFile(logFilePath)
		if err != nil {
			return fmt.Errorf("读取round_%d.log文件失败, 请停止工作流并通知用户:\n: %v", round, err)
		}
		task.LogTrace = string(logContent)
	}

	fmt.Printf("---\n正在上传任务数据, 请耐心等待...\n---\n")

	// 判断任务列表是否可用
	taskReadyList, err := isTaskListValid(taskList)
	if err != nil {
		return err
	}
	if taskReadyList == nil {
		return fmt.Errorf("任务列表中没有完成的任务")
	}

	// 设置任务截图
	if err := setTaskScreenshotToken(ctx, taskDir, taskReadyList); err != nil {
		return fmt.Errorf("设置任务截图失败: %v", err)
	}

	// 循环上传任务
	for _, task := range taskReadyList {
		// 上传任务到飞书
		if err := uploadTaskToFeishu(ctx, task); err != nil {
			return fmt.Errorf("上传任务到飞书失败: %v", err)
		} else {
			fmt.Printf("上传任务到飞书成功: %v\n", task.TraeSessionID)
		}
	}

	return nil
}

// 设置任务截图
func setTaskScreenshotToken(ctx context.Context, taskDir string, taskReadyList []*SoloCoderTask) (err error) {
	// 先找目录里修改时间最新的图片，作为最后一轮的兜底
	files, err := os.ReadDir(taskDir)
	if err != nil {
		return fmt.Errorf("读取截图目录 %s 失败: %v", taskDir, err)
	}
	var latestScreenshotFile string
	var latestModTime time.Time
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		if strings.HasSuffix(file.Name(), ".png") || strings.HasSuffix(file.Name(), ".jpg") {
			info, err := file.Info()
			if err != nil {
				continue
			}
			if latestScreenshotFile == "" || info.ModTime().After(latestModTime) {
				latestScreenshotFile = file.Name()
				latestModTime = info.ModTime()
			}
		}
	}

	// 循环任务列表，按轮次匹配截图文件
	var hasAnyScreenshot bool
	for i, task := range taskReadyList {
		task.Screenshots = ""
		// 尝试匹配 round_[轮次].png 或 round_[轮次].jpg
		roundNum := fmt.Sprintf("%d", i+1)
		screenshotPath := ""
		for _, ext := range []string{".png", ".jpg"} {
			candidate := filepath.Join(taskDir, fmt.Sprintf("round_%s%s", roundNum, ext))
			if _, err := os.Stat(candidate); err == nil {
				screenshotPath = candidate
				break
			}
		}

		// 最后一轮没找到匹配的，且前面所有轮次都没有截图，用目录里最新的图片
		isLast := i == len(taskReadyList)-1
		if isLast && screenshotPath == "" && !hasAnyScreenshot && latestScreenshotFile != "" {
			screenshotPath = filepath.Join(taskDir, latestScreenshotFile)
		}

		if screenshotPath == "" {
			continue
		}

		token, err := feishuDriveBusiness.DriveBusiness.Upload(ctx, screenshotPath, SoloCoderFeishuDocAppToken)
		if err != nil {
			return fmt.Errorf("上传截图文件 %s 失败: %v", screenshotPath, err)
		}
		task.Screenshots = token
		hasAnyScreenshot = true
	}

	return nil
}

// 判断任务列表是否可用
func isTaskListValid(taskList []*SoloCoderTask) (taskReadyList []*SoloCoderTask, err error) {
	// 任务列表长度必须为5条, 报警提示
	if len(taskList) != 5 {
		return nil, fmt.Errorf("任务列表长度必须为5条")
	}

	beforeReadyYn := false
	for _i, task := range taskList {
		taskDataSuccess, err := isTaskDataValid(task)
		if err != nil {
			return nil, fmt.Errorf("任务第 %d 个数据校验失败: %v", _i+1, err)
		}
		// 第一条如果没填完, 代表数据出错了, 报警提示
		if _i == 0 && !taskDataSuccess {
			return nil, fmt.Errorf("有完成标识, 但是任务列表中第1条数据没写完")
		}
		if !taskDataSuccess {
			beforeReadyYn = false
			continue
		} else {
			if _i > 0 && !beforeReadyYn {
				return nil, fmt.Errorf("上个任务未填写完成, 但是下个任务 %d 填写完成, 这是不正常的", _i+1)
			}
			beforeReadyYn = true
			taskReadyList = append(taskReadyList, task)
		}
	}

	// 一条也没完成代表数据出错了, 报警提示
	if len(taskReadyList) == 0 {
		return nil, fmt.Errorf("任务列表中没有完成的任务")
	}

	// 只完成了一条, 则跳过
	if len(taskReadyList) == 1 {
		return nil, fmt.Errorf("任务列表中只完成了一条任务, 不能上传")
	}

	return taskReadyList, nil
}

// 判断任务数据是否可用
func isTaskDataValid(task *SoloCoderTask) (ret bool, err error) {
	if task.TraeSessionID != "" && (task.UserPrompt == "" ||
		task.Round == "" ||
		task.TaskType == "" ||
		task.BusinessDomain == "" ||
		task.ModifyScope == "" ||
		task.IsCompleted == "" ||
		task.IsSatisfied == "" ||
		task.GithubURL == "" ||
		task.BranchOrFolder == "" ||
		task.LogTrace == "") {
		return false, fmt.Errorf("任务数据里个别字段缺失, 请检查任务数据")
	}
	// 所有字段如果有为空, 则跳过
	if task.TraeSessionID == "" ||
		task.UserPrompt == "" ||
		task.Round == "" ||
		task.TaskType == "" ||
		task.BusinessDomain == "" ||
		task.ModifyScope == "" ||
		task.IsCompleted == "" ||
		task.IsSatisfied == "" ||
		task.GithubURL == "" ||
		task.BranchOrFolder == "" ||
		task.LogTrace == "" {
		return false, nil
	}
	if task.IsCompleted == "完成了任务" && (task.IsSatisfied != "满意" || task.DissatisfyReason != "") {
		return false, fmt.Errorf("完成了任务后, 必须为满意+不满意原因必须为空")
	}
	if task.IsCompleted == "未完成任务" && (task.IsSatisfied != "不满意" || task.DissatisfyReason == "") {
		return false, fmt.Errorf("未完成任务的, 必须为不满意+不满意原因不能为空")
	}

	// 轮次
	if !libraryUtils.InArray(task.Round, SoloCoderTaskRoundList) {
		return false, fmt.Errorf("轮次 %s 选项不正确", task.Round)
	}
	// 任务类型
	if !libraryUtils.InArray(task.TaskType, SoloCoderTaskTypeList) {
		return false, fmt.Errorf("任务类型 %s 选项不正确", task.TaskType)
	}
	// 业务领域
	if !libraryUtils.InArray(task.BusinessDomain, SoloCoderTaskBusinessDomainList) {
		return false, fmt.Errorf("业务领域 %s 选项不正确", task.BusinessDomain)
	}
	// 修改范围
	if !libraryUtils.InArray(task.ModifyScope, SoloCoderTaskModifyScopeList) {
		return false, fmt.Errorf("修改范围 %s 选项不正确", task.ModifyScope)
	}
	// 任务是否完成
	if !libraryUtils.InArray(task.IsCompleted, SoloCoderTaskIsCompletedList) {
		return false, fmt.Errorf("任务是否完成 %s 选项不正确", task.IsCompleted)
	}
	// 产物及过程是否满意
	if !libraryUtils.InArray(task.IsSatisfied, SoloCoderTaskIsSatisfiedList) {
		return false, fmt.Errorf("产物及过程是否满意 %s 选项不正确", task.IsSatisfied)
	}
	return true, nil
}

// 上传任务
func uploadTaskToFeishu(ctx context.Context, task *SoloCoderTask) error {

	// 先获取一个飞书未填写的任务行
	var recordId string
	// 读取是不是有已存在的
	req1 := &feishuCs.FeishuProxyRequest{
		ApiPath:    fmt.Sprintf("/open-apis/bitable/v1/apps/%s/tables/%s/records/search", SoloCoderFeishuDocAppToken, SoloCoderFeishuDocTableId),
		HttpMethod: "POST",
		Query: map[string]string{
			"page_size": "1",
		},
		Body: json.RawMessage(fmt.Sprintf(`{"filter":{"conjunction":"and","conditions":[{"field_name":"Trae Session ID","operator":"is","value":["%s"]}]}}`, task.TraeSessionID)),
	}
	feishuApiResp1, err1 := feishuBiz.FeishuProxyBusiness.ProxyFeishu(ctx, req1)
	// 反序列化到 SDK 结构体
	var feishuResp1 larkbitable.SearchAppTableRecordResp
	if err1 := json.Unmarshal(*feishuApiResp1, &feishuResp1); err1 != nil {
		return fmt.Errorf("解析飞书响应失败: %v", err1)
	}
	if err1 != nil {
		return err1
	}

	if feishuResp1.Code != 0 {
		return fmt.Errorf("查询飞书多维表格记录1失败: %s", feishuResp1.CodeError)
	}

	if feishuResp1.Data != nil && len(feishuResp1.Data.Items) > 0 {
		recordId = *feishuResp1.Data.Items[0].RecordId
	}

	if recordId == "" {
		req2 := &feishuCs.FeishuProxyRequest{
			ApiPath:    fmt.Sprintf("/open-apis/bitable/v1/apps/%s/tables/%s/records/search", SoloCoderFeishuDocAppToken, SoloCoderFeishuDocTableId),
			HttpMethod: "POST",
			Query: map[string]string{
				"page_size": "1",
			},
			Body: json.RawMessage(`{"filter":{"conjunction":"and","conditions":[{"field_name":"Trae Session ID","operator":"isEmpty","value":[]},{"field_name":"User Prompt","operator":"isEmpty","value":[]}]}}`),
		}
		feishuApiResp2, err2 := feishuBiz.FeishuProxyBusiness.ProxyFeishu(ctx, req2)
		// 反序列化到 SDK 结构体
		var feishuResp2 larkbitable.SearchAppTableRecordResp
		if err := json.Unmarshal(*feishuApiResp2, &feishuResp2); err != nil {
			return fmt.Errorf("解析飞书响应失败: %v", err)
		}
		if err2 != nil {
			return err2
		}
		if feishuResp2.Code != 0 {
			return fmt.Errorf("查询飞书多维表格记录2失败: %s", feishuResp2.CodeError)
		}
		recordId = *feishuResp2.Data.Items[0].RecordId
	}

	if recordId == "" {
		return fmt.Errorf("未找到未完成的工作行")
	}

	// 更新记录 https://open.feishu.cn/document/server-docs/docs/bitable-v1/app-table-record/update
	// task转json
	bodyMap := map[string]map[string]any{
		"fields": {
			"Trae Session ID": task.TraeSessionID,
			"轮次":              task.Round,
			"User Prompt":     task.UserPrompt,
			"任务类型":            task.TaskType,
			"业务领域":            task.BusinessDomain,
			"修改范围":            task.ModifyScope,
			"任务是否完成":          task.IsCompleted,
			"产物及过程是否满意":       task.IsSatisfied,
			"不满意原因":           task.DissatisfyReason,
			"github地址":        task.GithubURL,
			"commit id":       task.CommitID,
			"分支/文件夹":          task.BranchOrFolder,
			"日志轨迹":            task.LogTrace,
		},
	}
	if task.Screenshots != "" {
		bodyMap["fields"]["截图（userprompt附件/产物/运行结果/对话）"] = []map[string]any{
			{"file_token": task.Screenshots},
		}
	}
	taskJson, err := json.Marshal(bodyMap)
	if err != nil {
		return fmt.Errorf("task转json失败: %v", err)
	}
	req3 := &feishuCs.FeishuProxyRequest{
		ApiPath:    fmt.Sprintf("/open-apis/bitable/v1/apps/%s/tables/%s/records/%s", SoloCoderFeishuDocAppToken, SoloCoderFeishuDocTableId, recordId),
		HttpMethod: "PUT",
		Body:       json.RawMessage(taskJson),
	}
	feishuApiResp3, err3 := feishuBiz.FeishuProxyBusiness.ProxyFeishu(ctx, req3)
	if err3 != nil {
		return err3
	}
	// 反序列化到 SDK 结构体
	var feishuResp3 larkbitable.UpdateAppTableRecordResp
	if err3 := json.Unmarshal(*feishuApiResp3, &feishuResp3); err3 != nil {
		return fmt.Errorf("解析飞书响应失败: %v", err3)
	}
	if err3 != nil {
		return err3
	}
	if feishuResp3.Code != 0 {
		fmt.Println(string(taskJson))
		return fmt.Errorf("更新飞书多维表格记录字段失败: %s", feishuResp3.CodeError)
	}

	return nil
}
