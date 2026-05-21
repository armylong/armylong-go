package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	feishuCloudDocBusiness "github.com/armylong/armylong-go/internal/business/feishu/cloud_doc"
	feishuDriveBusiness "github.com/armylong/armylong-go/internal/business/feishu/cloud_file"
	configWork "github.com/armylong/armylong-go/internal/common/config"
	libraryUtils "github.com/armylong/go-library/utils"
	larkcore "github.com/larksuite/oapi-sdk-go/v3/core"
	larkbitable "github.com/larksuite/oapi-sdk-go/v3/service/bitable/v1"
	"github.com/spf13/cast"
	"github.com/urfave/cli/v2"
)

const (
	workHome         = "/Users/zhangzelong/works/coding700"
	defaultImageName = "repo"
)

const (
	feishuDocAppToken = `ULuObnT5cajntxsxZiGc4YyOnDh`
	feishuDocTableId  = `tblhLmLID4ZMBpDO`
	feishuDocViewId   = `vewxWP7trZ`
)

type container struct {
	Name        string
	SshPort     int
	HttpPort    int
	DevHttpPort int
	ModelName   string
	RolloutId   int
}

var Containers []container = []container{
	{
		Name:        "2221",
		SshPort:     2221,
		HttpPort:    81,
		DevHttpPort: 9001,
		ModelName:   "Doubao-Seed-2.0-Code",
		RolloutId:   1,
	},
	{
		Name:        "2222",
		SshPort:     2222,
		HttpPort:    82,
		DevHttpPort: 9002,
		ModelName:   "gpt-5.4",
		RolloutId:   2,
	},
	{
		Name:        "2223",
		SshPort:     2223,
		HttpPort:    83,
		DevHttpPort: 9003,
		ModelName:   "gemini-3.1-p",
		RolloutId:   3,
	},
	{
		Name:        "2224",
		SshPort:     2224,
		HttpPort:    84,
		DevHttpPort: 9004,
		ModelName:   "DeepSeek-v4-Pro",
		RolloutId:   4,
	},
	{
		Name:        "2225",
		SshPort:     2225,
		HttpPort:    85,
		DevHttpPort: 9005,
		ModelName:   "MinMax-M2.7,GLM-5.1,Qwen3.6-Plus",
		RolloutId:   5,
	},
}

func Coding700Handler(c *cli.Context) error {
	return nil
}

func Coding700InitHandler(c *cli.Context) error {
	baseProjectName := c.String(`base`)
	projectName := c.String(`project`)

	if baseProjectName == "" && projectName == "" {
		return fmt.Errorf("基础项目名称和项目名称不能为空")
	}

	if baseProjectName != `` {
		return cpHandler(baseProjectName)
	} else {
		imageName := c.String(`image`)
		return initHandler(projectName, imageName)
	}
}

// 拷贝项目
func cpHandler(baseProjectName string) error {
	// 拷贝 /Users/zhangzelong/works/coding700/[baseProjectName] 到 coding700目录下, 命名格式: 05161(月日序号, 从01开始, 检测目录里已存在则序号+1)
	srcDir := filepath.Join(workHome, baseProjectName)
	if _, err := os.Stat(srcDir); os.IsNotExist(err) {
		return fmt.Errorf("源目录不存在: %s", srcDir)
	}

	prefix := time.Now().Format("0102")

	seq := 1
	entries, err := os.ReadDir(workHome)
	if err != nil {
		return fmt.Errorf("读取目录失败: %v", err)
	}
	var seqs []int
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, prefix) {
			parts := strings.SplitN(name, prefix, 2)
			if len(parts) == 2 {
				if n, err := strconv.Atoi(parts[1]); err == nil {
					seqs = append(seqs, n)
				}
			}
		}
	}
	if len(seqs) > 0 {
		sort.Ints(seqs)
		seq = seqs[len(seqs)-1] + 1
	}

	// 拷贝目录
	dstDir := filepath.Join(workHome, fmt.Sprintf("%s%d", prefix, seq))
	cmd := exec.Command("cp", "-r", srcDir, dstDir)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("拷贝目录失败: %v, output: %s", err, string(output))
	}

	// 删除git标识
	gitDir := filepath.Join(dstDir, "repo", ".git")
	fmt.Printf("gitDir: %s\n", gitDir)
	if _, err := os.Stat(gitDir); err == nil {
		os.RemoveAll(gitDir)
	}
	fmt.Printf("拷贝成功: %s -> %s\n", srcDir, dstDir)

	return nil
}

// 初始化项目
func initHandler(projectName string, imageName string) error {
	// 默认都在这个目录进行操作 workHome/[projectName]/repo
	projectDir := filepath.Join(workHome, projectName)
	repoDir := filepath.Join(projectDir, "repo")
	if _, err := os.Stat(repoDir); os.IsNotExist(err) {
		return fmt.Errorf("仓库目录不存在: %s", repoDir)
	}

	// 删除远程仓库 gh repo delete armylong/longt --yes
	cmd := exec.Command("gh", "api", "repos/armylong/"+projectName)
	output, err := cmd.CombinedOutput()
	if err == nil {
		cmd = exec.Command("gh", "repo", "delete", "armylong/"+projectName, "--yes")
		cmd.Dir = repoDir
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("gh repo delete 失败: %v, output: %s", err, string(output))
		}
		fmt.Printf("gh repo delete 成功: armylong/%s\n", projectName)
	} else {
		if strings.Contains(string(output), "404") {
			fmt.Printf("远程仓库不存在: armylong/%s\n", projectName)
		} else {
			return fmt.Errorf("gh api 查询仓库失败: %v, output: %s", err, string(output))
		}
	}

	// 删除.git目录
	gitDir := filepath.Join(repoDir, ".git")
	os.RemoveAll(gitDir)
	fmt.Printf("git目录删除成功: %s\n", gitDir)

	// 初始化git仓库: git init
	cmd = exec.Command("git", "init")
	cmd.Dir = repoDir
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git init 失败: %v, output: %s", err, string(output))
	}
	fmt.Printf("git init 成功: %s\n", repoDir)

	// 添加所有文件到git仓库: git add .
	cmd = exec.Command("git", "add", ".")
	cmd.Dir = repoDir
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git add 失败: %v, output: %s", err, string(output))
	}
	fmt.Printf("git add 成功: %s\n", repoDir)

	// 提交所有文件到git仓库: git commit -m "first commit"
	cmd = exec.Command("git", "commit", "-m", "first commit")
	cmd.Dir = repoDir
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git commit 失败: %v, output: %s", err, string(output))
	}
	fmt.Printf("git commit 成功: %s\n", repoDir)

	// 推送本地仓库到github: gh repo create [projectName] --public --source=. --push
	cmd = exec.Command("gh", "repo", "create", projectName, "--public", "--source=.", "--push")
	cmd.Dir = repoDir
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("gh repo create 失败: %v, output: %s", err, string(output))
	}
	fmt.Printf("gh repo create 成功: %s\n", repoDir)

	// 删除所有容器 docker rm -f $(docker ps -aq)
	exec.Command("sh", "-c", "docker rm -f $(docker ps -aq)").Run()
	fmt.Printf("所有容器删除成功\n")

	// 删除所有没有tag且最近未使用的镜像 docker image prune -f
	exec.Command("sh", "-c", "docker image prune -f").Run()
	fmt.Printf("所有无用镜像清理成功\n")

	// 如果imageName不为空, 则构建镜像(构建前删除旧的同名镜像): docker build -t repo .
	if imageName != "" {
		exec.Command("docker", "rmi", "-f", imageName).Run()
	} else {
		imageName = defaultImageName
	}

	// 如果镜像不存在, 则构建
	if err := exec.Command("docker", "image", "inspect", imageName).Run(); err != nil {
		cmd = exec.Command("docker", "build", "-t", imageName, "-f", "Dockerfile.dev", ".")
		cmd.Dir = projectDir
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("docker build 失败: %v", err)
		}
		fmt.Printf("镜像构建成功: %s\n", imageName)
	} else {
		fmt.Printf("镜像已存在, 跳过构建: %s\n", imageName)
	}

	// 启动五个docker容器
	// docker run -d -p 8001:80 -p 2221:22 --name 2221 [repoName]
	// docker run -d -p 8002:80 -p 2222:22 --name 2222 [repoName]
	// docker run -d -p 8003:80 -p 2223:22 --name 2223 [repoName]
	// docker run -d -p 8004:80 -p 2224:22 --name 2224 [repoName]
	// docker run -d -p 8005:80 -p 2225:22 --name 2225 [repoName]
	containerNames := []string{}
	for _, container := range Containers {
		sshPort := container.SshPort
		httpPort := container.HttpPort
		devHttpPort := container.DevHttpPort
		if err := createContainer(container.Name, imageName, httpPort, sshPort, devHttpPort); err != nil {
			return err
		}
		containerNames = append(containerNames, container.Name)
		fmt.Printf("容器启动成功: %s (http=%d, ssh=%d, devHttp=%d)\n", container.Name, httpPort, sshPort, devHttpPort)
	}

	// 获取远程仓库url gh repo view armylong/05161 --json url --jq .url
	remoteRepoUrl := ""
	cmd = exec.Command("gh", "repo", "view", "armylong/"+projectName, "--json", "url", "--jq", ".url")
	if output, err := cmd.CombinedOutput(); err == nil {
		remoteRepoUrl = strings.TrimSpace(string(output))
	}

	// 将repo目录压缩zip（解压后直接是代码文件，不含repo目录层）
	zipFile := filepath.Join(projectDir, "repo.zip")
	cmd = exec.Command("zip", "-r", zipFile, ".")
	cmd.Dir = repoDir
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("压缩repo目录失败: %v, output: %s", err, string(output))
	}
	fmt.Printf("repo.zip压缩成功: %s\n", zipFile)

	// 将重要数据写入到 projectDir 的 project.json中
	projectJson := map[string]string{
		"project_name":      projectName,
		"repo_url":          remoteRepoUrl,
		"docker_image":      imageName,
		"docker_containers": strings.Join(containerNames, ","),
	}
	projectJsonFile := filepath.Join(projectDir, "project.json")
	projectJsonData, err := json.MarshalIndent(projectJson, "", "  ")
	if err != nil {
		return fmt.Errorf("写入project.json失败: %v", err)
	}
	if err = os.WriteFile(projectJsonFile, projectJsonData, 0644); err != nil {
		return fmt.Errorf("写入project.json失败: %v", err)
	}

	// 写入repo.json
	repoJson := map[string]any{
		"repo_url":          remoteRepoUrl,
		"repo_type":         "公有仓库",
		"language":          "golang",
		"task_count":        "7",
		"environment_notes": "",
		"dockerfile":        []any{},
		"repo":              []any{},
	}
	repoJsonFile := filepath.Join(projectDir, "repo.json")
	repoJsonData, err := json.MarshalIndent(repoJson, "", "  ")
	if err != nil {
		return fmt.Errorf("写入repo.json失败: %v", err)
	}
	if err = os.WriteFile(repoJsonFile, repoJsonData, 0644); err != nil {
		return fmt.Errorf("写入repo.json失败: %v", err)
	}

	return nil
}

// 重置某个容器
func Coding700ResetHandler(c *cli.Context) error {
	// projectName := c.String(`project`)
	// if projectName == "" {
	// 	return fmt.Errorf("project is required")
	// }
	containersStr := c.String(`container`)

	var containerNames []string
	if containersStr == "" {
		for _, container := range Containers {
			containerNames = append(containerNames, container.Name)
		}
	} else {
		containerNames = strings.Split(containersStr, ",")
	}

	// 重启容器
	for _, containerName := range containerNames {
		// 获取容器的镜像名称
		output, err := exec.Command("docker", "inspect", "--format={{.Config.Image}}", containerName).Output()
		if err != nil {
			return fmt.Errorf("获取容器 %s 镜像名称失败: %v", containerName, err)
		}
		imageName := strings.TrimSpace(string(output))

		// 获取容器的端口映射（通过inspect获取，停止的容器也能查到）
		portOutput, err := exec.Command("docker", "inspect", "--format={{range $p, $conf := .HostConfig.PortBindings}}{{if $conf}}-p {{(index $conf 0).HostPort}}:{{$p}} {{end}}{{end}}", containerName).Output()
		if err != nil {
			return fmt.Errorf("获取容器 %s 端口映射失败: %v", containerName, err)
		}
		ports := strings.TrimSpace(string(portOutput))
		fmt.Printf("容器 %s 镜像: %s, 端口: %s\n", containerName, imageName, ports)

		var httpPort, sshPort, devHttpPort int
		for _, item := range strings.Split(ports, " ") {
			item = strings.TrimSpace(item)
			if item == "" || item == "-p" {
				continue
			}
			// 格式: 2221:22/tcp
			if !strings.Contains(item, ":") || !strings.Contains(item, "/tcp") {
				continue
			}
			mappingParts := strings.SplitN(item, ":", 2)
			if len(mappingParts) != 2 {
				continue
			}
			hostPort, err := strconv.Atoi(mappingParts[0])
			if err != nil {
				continue
			}
			containerPort := strings.Split(mappingParts[1], "/")[0]

			switch containerPort {
			case "80":
				httpPort = hostPort
			case "22":
				sshPort = hostPort
			}
		}
		if httpPort == 0 || sshPort == 0 {
			return fmt.Errorf("容器 %s 端口映射错误", containerName)
		}

		// 删除旧容器
		if err := exec.Command("docker", "rm", "-f", containerName).Run(); err != nil {
			return fmt.Errorf("删除容器 %s 失败: %v", containerName, err)
		}

		// 从配置获取devHttpPort
		devHttpPort = 0
		for _, c := range Containers {
			if c.Name == containerName {
				devHttpPort = c.DevHttpPort
				break
			}
		}
		if devHttpPort == 0 {
			return fmt.Errorf("容器 %s 未找到devHttpPort配置", containerName)
		}
		if err := createContainer(containerName, imageName, httpPort, sshPort, devHttpPort); err != nil {
			return err
		}

		fmt.Printf("容器 %s 重置成功启动 (http=%d, ssh=%d, devHttp=%d)\n", containerName, httpPort, sshPort, devHttpPort)
	}

	return nil
}

// 创建容器
func createContainer(containerName, imageName string, httpPort, sshPort, devHttpPort int) error {
	if output, err := exec.Command("docker", "run", "-d",
		"-p", fmt.Sprintf("%d:80", httpPort),
		"-p", fmt.Sprintf("%d:22", sshPort),
		// "-p", fmt.Sprintf("%d:81", devHttpPort),
		"--name", containerName,
		imageName,
	).CombinedOutput(); err != nil {
		return fmt.Errorf("docker run %s 失败: %v, output: %s", containerName, err, string(output))
	}
	// 将容器内的环境变量写入/etc/profile.d/docker-env.sh, 使SSH登录后也能读取
	if output, err := exec.Command("docker", "exec", containerName, "sh", "-c",
		"export -p > /etc/profile.d/docker-env.sh",
	).CombinedOutput(); err != nil {
		return fmt.Errorf("导出环境变量到 %s 失败: %v, output: %s", containerName, err, string(output))
	}
	return nil
}

// 收集任务成果 collectTaskResults
func Coding700CollectTaskResultsHandler(c *cli.Context) error {

	projectName := c.String(`project`)
	if projectName == "" {
		return fmt.Errorf("projectName is required")
	}
	promptId := cast.ToInt(c.String(`prompt_id`))
	if promptId == 0 {
		return fmt.Errorf("请输入题目ID")
	}
	rolloutIdsStr := c.String(`rollout_id`)

	var rolloutIds []int
	if rolloutIdsStr == "" {
		for _, container := range Containers {
			rolloutIds = append(rolloutIds, cast.ToInt(container.RolloutId))
		}
	} else {
		rolloutIdsTmp := strings.Split(rolloutIdsStr, ",")
		for _, rolloutIdStr := range rolloutIdsTmp {
			rolloutId := cast.ToInt(rolloutIdStr)
			if rolloutId == 0 {
				return fmt.Errorf("rolloutId %s 格式错误", rolloutIdStr)
			}
			rolloutIds = append(rolloutIds, rolloutId)
		}
	}

	projectDir := filepath.Join(workHome, projectName)
	if _, err := os.Stat(projectDir); os.IsNotExist(err) {
		return fmt.Errorf("项目目录不存在: %s", projectDir)
	}
	// 不存在就创建提示词目录
	promptDir := filepath.Join(projectDir, fmt.Sprintf("prompt_%d", promptId))
	if _, err := os.Stat(promptDir); os.IsNotExist(err) {
		if err := os.MkdirAll(promptDir, 0755); err != nil {
			return fmt.Errorf("创建提示词目录 %s 失败: %v", promptDir, err)
		}
	}
	for _, rolloutId := range rolloutIds {
		containerName := getContainerNameByRolloutId(rolloutId)
		if containerName == "" {
			return fmt.Errorf("rolloutId %d 对应的容器不存在", rolloutId)
		}

		// 不存在就创建子任务目录
		rolloutDir := filepath.Join(promptDir, fmt.Sprintf("rollout_%d", rolloutId))
		if _, err := os.Stat(rolloutDir); os.IsNotExist(err) {
			if err := os.MkdirAll(rolloutDir, 0755); err != nil {
				return fmt.Errorf("创建子任务目录 %s 失败: %v", rolloutDir, err)
			}
		}

		// 拷贝diff文件
		patchFilePath := filepath.Join(rolloutDir, `diff.patch`)
		output, err := exec.Command("docker", "exec", containerName, "sh", "-c", "cd /app && git add -A && git diff --cached").Output()
		if err != nil {
			return fmt.Errorf("diff 失败: %v, output: %s", err, string(output))
		}
		if err := os.WriteFile(patchFilePath, output, 0644); err != nil {
			return fmt.Errorf("写入patch文件失败: %v", err)
		}
		fmt.Printf("diff文件生成 成功: %s\n", patchFilePath)

		// 拷贝/app目录
		if err := exec.Command("docker", "cp", fmt.Sprintf("%s:/app", containerName), rolloutDir).Run(); err != nil {
			return fmt.Errorf("拷贝容器 %s 的/app目录到 %s 失败: %v", containerName, rolloutDir, err)
		}
		fmt.Printf("app目录拷贝 成功: %s\n", rolloutDir)

	}

	return nil
}

func getContainerNameByRolloutId(rolloutId int) string {
	for _, container := range Containers {
		if container.RolloutId == rolloutId {
			return container.Name
		}
	}
	return ""
}

type Coding700FeishuData struct {
	RecordID             string `json:"record_id,omitempty"`
	Coding700RepoData    *Coding700RepoData
	Coding700PromptData  *Coding700PromptData
	Coding700RolloutData *Coding700RolloutData
}

type Coding700RepoData struct {
	RepoType         string                   `json:"repo_type,omitempty"`
	Language         string                   `json:"language,omitempty"`
	RepoURL          string                   `json:"repo_url,omitempty"`
	TaskCount        string                   `json:"task_count,omitempty"`
	EnvironmentNotes string                   `json:"environment_notes,omitempty"`
	Repo             []Coding700FeishuFileObj `json:"repo,omitempty"`
	Dockerfile       []Coding700FeishuFileObj `json:"dockerfile,omitempty"`
}

type Coding700PromptData struct {
	PromptIndex  string   `json:"prompt_index,omitempty"`
	Prompt       string   `json:"prompt,omitempty"`
	Difficulty   string   `json:"difficulty,omitempty"`  // 难度
	Category     string   `json:"category,omitempty"`    // 分类
	TechStack    string   `json:"tech_stack,omitempty"`  // 技术栈
	ModuleTags   string   `json:"module_tags,omitempty"` // 涉及模块
	ParentRecord []string `json:"父记录,omitempty"`
}

type Coding700RolloutData struct {
	RolloutID    string                   `json:"rollout_id,omitempty"`
	SessionID    string                   `json:"session_id,omitempty"`
	ModelName    string                   `json:"model_name,omitempty"` // 模型名称
	Score        string                   `json:"score,omitempty"`
	ScoreReason  string                   `json:"score_reason,omitempty"`
	GitDiff      []Coding700FeishuFileObj `json:"git_diff,omitempty"`
	Notes        string                   `json:"notes,omitempty"`
	ParentRecord []string                 `json:"父记录,omitempty"`
}

type Coding700FeishuFileObj struct {
	FileToken string `json:"file_token"`
}

// 上传任务数据
func Coding700UploadTaskDataHandler(c *cli.Context) error {

	ctx := c.Context

	// 循环WorkHome下所有目录, 判断是否为未上传题目目录, 判断目录中是否有: configWork.WorkDoneFileName
	dirs, err := os.ReadDir(workHome)
	if err != nil {
		return fmt.Errorf("读取目录 %s 失败: %v", workHome, err)
	}

	for _, dir := range dirs {
		if !dir.IsDir() {
			continue
		}

		// 判断目录中是否有上传完成标记文件, 有则跳过
		uploadDoneFile := filepath.Join(workHome, dir.Name(), configWork.UploadDoneFileName)
		if _, err := os.Stat(uploadDoneFile); err == nil {
			continue
		}
		// 判断目录中是否有完成标记文件, 没有则跳过
		doneFile := filepath.Join(workHome, dir.Name(), configWork.WorkDoneFileName)
		if _, err := os.Stat(doneFile); os.IsNotExist(err) {
			continue
		}

		// 检查repo.json(1个), prompt.json(7个), rollout.json(35个) 是否存在, 以及格式是否正确
		workDir := filepath.Join(workHome, dir.Name())
		feishuDataList, err := Coding700FormatJsonFile(ctx, workDir)
		if err != nil {
			return fmt.Errorf("格式化json文件失败: %v", err)
		}

		if len(feishuDataList) != 43 {
			return fmt.Errorf("json文件格式错误, 期望43个记录, 实际 %d", len(feishuDataList))
		}

		// 循环feishuDataList, 上传到飞ishu
		repoRecordId := ""
		beforePromptRecordId := ""
		for _, feishuData := range feishuDataList {
			logStr := ""
			if feishuData.Coding700RepoData != nil {
				// 上传任务到飞书(这个放到最前面, 是为了拿第一个记录id)
				_, err = uploadFeishuData(ctx, &feishuData)
				repoRecordId = feishuData.RecordID

				logStr = fmt.Sprintf("recordID: %s, repoURL: %s", feishuData.RecordID, feishuData.Coding700RepoData.RepoURL)
			} else if feishuData.Coding700PromptData != nil {
				// 上传任务到飞书
				feishuData.Coding700PromptData.ParentRecord = []string{repoRecordId}
				_, err = uploadFeishuData(ctx, &feishuData)
				beforePromptRecordId = feishuData.RecordID

				logStr = fmt.Sprintf("recordID: %s, - promptIndex: %s", feishuData.RecordID, feishuData.Coding700PromptData.PromptIndex)
			} else if feishuData.Coding700RolloutData != nil {
				// 上传任务到飞书
				feishuData.Coding700RolloutData.ParentRecord = []string{beforePromptRecordId}
				_, err = uploadFeishuData(ctx, &feishuData)

				logStr = fmt.Sprintf("recordID: %s, -- rolloutID: %s", feishuData.RecordID, feishuData.Coding700RolloutData.RolloutID)
			} else {
				return fmt.Errorf("飞书记录结构体异常, 实际 %s", feishuData.RecordID)
			}

			if feishuData.RecordID == "" {
				return fmt.Errorf("上传任务到飞书失败, %s, err: %v", logStr, err)
			}
			if err != nil {
				return fmt.Errorf("上传任务到飞书失败, %s, err: %v", logStr, err)
			} else {
				fmt.Printf("上传任务到飞书成功, %s\n", logStr)
			}
		}
		// 上传完成后, 写入上传完成标记文件
		if err := os.WriteFile(uploadDoneFile, []byte("1"), 0644); err != nil {
			return fmt.Errorf("写入上传完成标记文件 %s 失败: %v", uploadDoneFile, err)
		}
	}

	return nil
}

// 检查repo.json(1个), prompt.json(7个), rollout.json(35个) 是否存在, 以及格式是否正确
func Coding700FormatJsonFile(ctx context.Context, workDir string) (ret []Coding700FeishuData, err error) {
	// 检查repo.json是否存在, 以及格式是否正确
	repoJsonDir := filepath.Join(workDir, "repo.json")
	if _, err = os.Stat(repoJsonDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("repo.json 不存在")
	}
	// 解析repo.json文件
	// 解析repo.json
	repoJsonData, err := os.ReadFile(repoJsonDir)
	if err != nil {
		return nil, fmt.Errorf("读取工作文件 %s 失败: %v", repoJsonDir, err)
	}
	var repoData Coding700RepoData
	if err = json.Unmarshal(repoJsonData, &repoData); err != nil {
		return nil, fmt.Errorf("解析工作文件 %s 失败: %v", repoJsonDir, err)
	}

	// repo.json字段检查
	if !libraryUtils.InArray(repoData.RepoType, []string{"公有仓库", "私有仓库"}) {
		return nil, fmt.Errorf("repo_type 只能是 公有仓库 或 私有仓库")
	}
	if repoData.Language == "" {
		return nil, fmt.Errorf("language 不能为空")
	}
	if repoData.RepoURL == "" {
		return nil, fmt.Errorf("repo_url 不能为空")
	}
	taskCount := cast.ToInt(repoData.TaskCount)
	if taskCount <= 0 {
		return nil, fmt.Errorf("task_count 必须大于0")
	}

	repoRecordID, err := Coding700GetRepoRecord(ctx, repoData.RepoURL)
	if err != nil {
		return nil, fmt.Errorf("获取仓库记录, 飞书报错: %v", err)
	}

	repoZipFileToken, err := feishuDriveBusiness.DriveBusiness.UploadAll(ctx, filepath.Join(workDir, "repo.zip"), feishuDocAppToken)
	if err != nil {
		return nil, fmt.Errorf("上传仓库文件失败: %v", err)
	}
	if repoZipFileToken == "" {
		return nil, fmt.Errorf("repo.zip 不能为空")
	}
	repoData.Repo = []Coding700FeishuFileObj{
		{
			FileToken: repoZipFileToken,
		},
	}

	dockerfileToken, err := feishuDriveBusiness.DriveBusiness.UploadAll(ctx, filepath.Join(workDir, "Dockerfile"), feishuDocAppToken)
	if err != nil {
		return nil, fmt.Errorf("上传Dockerfile文件失败: %v", err)
	}
	if dockerfileToken == "" {
		return nil, fmt.Errorf("dockerfile 不能为空")
	}
	repoData.Dockerfile = []Coding700FeishuFileObj{
		{
			FileToken: dockerfileToken,
		},
	}

	ret = append(ret, Coding700FeishuData{
		RecordID:          repoRecordID,
		Coding700RepoData: &repoData,
	})

	// 循环检查prompt_[1-7].json是否存在, 以及格式是否正确
	for promptId := 1; promptId <= 7; promptId++ {
		promptDir := filepath.Join(workDir, fmt.Sprintf("prompt_%d", promptId))
		promptJsonPath := filepath.Join(promptDir, "prompt.json")
		if _, err = os.Stat(promptJsonPath); os.IsNotExist(err) {
			return nil, fmt.Errorf("prompt_%d.json 不存在", promptId)
		}
		// 解析prompt.json文件
		promptJsonData, err := os.ReadFile(promptJsonPath)
		if err != nil {
			return nil, fmt.Errorf("读取工作文件 %s 失败: %v", promptJsonPath, err)
		}
		var promptData Coding700PromptData
		if err = json.Unmarshal(promptJsonData, &promptData); err != nil {
			return nil, fmt.Errorf("解析工作文件 %s 失败: %v", promptJsonPath, err)
		}

		// prompt.json字段检查
		promptId := cast.ToInt(promptData.PromptIndex)
		if !libraryUtils.InArray(promptId, []int{1, 2, 3, 4, 5, 6, 7}) {
			return nil, fmt.Errorf("prompt_index 只能是 1-7")
		}
		if promptData.Prompt == "" {
			return nil, fmt.Errorf("prompt 不能为空")
		}
		if !libraryUtils.InArray(promptData.Difficulty, []string{"简单", "中等", "困难"}) {
			return nil, fmt.Errorf("difficulty 只能是 简单, 中等, 难难")
		}
		if !libraryUtils.InArray(promptData.Category, []string{"代码生成", "Bug修复/调试", "Bug 修复 / 调试", "代码重构", "功能迭代", "测试", "代码理解与分析", "DevOps/工程化"}) {
			return nil, fmt.Errorf("category 只能是 代码生成, Bug修复/调试, Bug 修复 / 调试, 代码重构, 功能迭代, 测试, 代码理解与分析, DevOps/工程化")
		}
		if promptData.Category == "Bug修复/调试" {
			promptData.Category = "Bug 修复 / 调试"
		}
		if promptData.TechStack == "" {
			return nil, fmt.Errorf("tech_stack 不能为空")
		}
		if promptData.ModuleTags == "" {
			return nil, fmt.Errorf("module_tags 不能为空")
		}

		promptRecordID, err := Coding700GetPromptRecord(ctx, repoRecordID, promptId)
		if err != nil {
			return nil, fmt.Errorf("获取prompt记录, 飞书报错: %v", err)
		}
		promptData.ParentRecord = []string{repoRecordID}
		ret = append(ret, Coding700FeishuData{
			RecordID:            promptRecordID,
			Coding700PromptData: &promptData,
		})

		// 循环检查rollout[1-5].json是否存在, 以及格式是否正确
		for rolloutId := 1; rolloutId <= 5; rolloutId++ {
			rolloutDir := filepath.Join(promptDir, fmt.Sprintf("rollout_%d", rolloutId))
			rolloutJsonPath := filepath.Join(rolloutDir, "rollout.json")
			if _, err = os.Stat(rolloutJsonPath); os.IsNotExist(err) {
				return nil, fmt.Errorf("rollout.json 不存在")
			}
			// 解析rollout.json文件
			rolloutJsonData, err := os.ReadFile(rolloutJsonPath)
			if err != nil {
				return nil, fmt.Errorf("读取工作文件 %s 失败: %v", rolloutJsonPath, err)
			}
			var rolloutData Coding700RolloutData
			if err = json.Unmarshal(rolloutJsonData, &rolloutData); err != nil {
				return nil, fmt.Errorf("解析工作文件 %s 失败: %v", rolloutJsonPath, err)
			}
			// rollout.json字段检查
			rolloutID := cast.ToInt(rolloutData.RolloutID)
			if !libraryUtils.InArray(rolloutID, []int{1, 2, 3, 4, 5}) {
				return nil, fmt.Errorf("rollout_id 只能是 1-5")
			}
			if rolloutData.SessionID == "" {
				return nil, fmt.Errorf("session_id 不能为空")
			}
			if !libraryUtils.InArray(rolloutData.ModelName, []string{"Doubao-Seed-2.0-Code", "GPT5.4", "Gemini 3.1 pro", "DeepSeek-v4", "MinMax-M2.7", "GLM-5.1", "Qwen3.6-Plus"}) {
				return nil, fmt.Errorf("model_name 只能是 Doubao-Seed-2.0-Code, GPT5.4, Gemini 3.1 pro, DeepSeek-v4, MinMax-M2.7, GLM-5.1, Qwen3.6-Plus")
			}
			if !libraryUtils.InArray(rolloutData.Score, []string{"0", "1", "2"}) {
				return nil, fmt.Errorf("score 只能是 0, 1, 2")
			}
			if rolloutData.ScoreReason == "" {
				return nil, fmt.Errorf("score_reason 不能为空")
			}

			rolloutRecordID, err := Coding700GetRolloutRecord(ctx, promptRecordID, rolloutID)
			if err != nil {
				return nil, fmt.Errorf("获取rollout记录, 飞书报错: %v", err)
			}
			gitDiffFileToken, err := feishuDriveBusiness.DriveBusiness.UploadAll(ctx, filepath.Join(rolloutDir, "diff.patch"), feishuDocAppToken)
			if err != nil {
				return nil, fmt.Errorf("上传diff.patch文件失败: %v", err)
			}
			if gitDiffFileToken == "" {
				return nil, fmt.Errorf("git_diff 不能为空")
			}
			rolloutData.GitDiff = []Coding700FeishuFileObj{
				{
					FileToken: gitDiffFileToken,
				},
			}
			rolloutData.ParentRecord = []string{promptRecordID}
			ret = append(ret, Coding700FeishuData{
				RecordID:             rolloutRecordID,
				Coding700RolloutData: &rolloutData,
			})
		}
	}
	return ret, nil
}

func Coding700GetRepoRecord(ctx context.Context, repoUrl string) (ret string, err error) {
	fmt.Printf("检查repo记录 %s\n", repoUrl)
	req := larkbitable.NewSearchAppTableRecordReqBuilder().
		AppToken(feishuDocAppToken).
		TableId(feishuDocTableId).
		PageSize(1).
		Body(larkbitable.NewSearchAppTableRecordReqBodyBuilder().
			ViewId(feishuDocViewId).
			Filter(&larkbitable.FilterInfo{
				Conjunction: larkcore.StringPtr(`and`),
				Conditions: []*larkbitable.Condition{
					{
						FieldName: larkcore.StringPtr(`repo_url`),
						Operator:  larkcore.StringPtr(`is`),
						Value:     []string{repoUrl},
					},
				},
			}).
			// AutomaticFields().
			Build()).
		Build()

	feishuResp, err := feishuCloudDocBusiness.BaseTablesBusiness.SearchBaseTables(ctx, req)
	if err != nil {
		return "", err
	}
	if feishuResp == nil || feishuResp.Data == nil || len(feishuResp.Data.Items) == 0 {
		return "", nil
	}
	return *feishuResp.Data.Items[0].RecordId, nil
}

func Coding700GetPromptRecord(ctx context.Context, repoRecordId string, promptId int) (ret string, err error) {
	fmt.Printf("- 检查prompt记录 repoRecordId:%s, prompt_index:%d\n", repoRecordId, promptId)
	req := larkbitable.NewSearchAppTableRecordReqBuilder().
		AppToken(feishuDocAppToken).
		TableId(feishuDocTableId).
		PageSize(1).
		Body(larkbitable.NewSearchAppTableRecordReqBodyBuilder().
			ViewId(feishuDocViewId).
			Filter(&larkbitable.FilterInfo{
				Conjunction: larkcore.StringPtr(`and`),
				Conditions: []*larkbitable.Condition{
					{
						FieldName: larkcore.StringPtr(`prompt_index`),
						Operator:  larkcore.StringPtr(`is`),
						Value:     []string{fmt.Sprintf("%d", promptId)},
					},
					{
						FieldName: larkcore.StringPtr(`父记录`),
						Operator:  larkcore.StringPtr(`is`),
						Value:     []string{repoRecordId},
					},
				},
			}).
			// AutomaticFields().
			Build()).
		Build()

	feishuResp, err := feishuCloudDocBusiness.BaseTablesBusiness.SearchBaseTables(ctx, req)
	if err != nil {
		return "", err
	}
	if feishuResp == nil || feishuResp.Data == nil || len(feishuResp.Data.Items) == 0 {
		return "", nil
	}
	return *feishuResp.Data.Items[0].RecordId, nil
}

func Coding700GetRolloutRecord(ctx context.Context, promptRecordId string, rolloutId int) (ret string, err error) {
	time.Sleep(1 * time.Second)
	fmt.Printf("-- 检查rollout记录 promptRecordId:%s, rollout_id:%d\n", promptRecordId, rolloutId)
	req := larkbitable.NewSearchAppTableRecordReqBuilder().
		AppToken(feishuDocAppToken).
		TableId(feishuDocTableId).
		PageSize(1).
		Body(larkbitable.NewSearchAppTableRecordReqBodyBuilder().
			ViewId(feishuDocViewId).
			Filter(&larkbitable.FilterInfo{
				Conjunction: larkcore.StringPtr(`and`),
				Conditions: []*larkbitable.Condition{
					{
						FieldName: larkcore.StringPtr(`rollout_id`),
						Operator:  larkcore.StringPtr(`is`),
						Value:     []string{fmt.Sprintf("%d", rolloutId)},
					},
					{
						FieldName: larkcore.StringPtr(`父记录`),
						Operator:  larkcore.StringPtr(`is`),
						Value:     []string{promptRecordId},
					},
				},
			}).
			// AutomaticFields().
			Build()).
		Build()

	feishuResp, err := feishuCloudDocBusiness.BaseTablesBusiness.SearchBaseTables(ctx, req)
	if err != nil {
		return "", err
	}
	if feishuResp == nil || feishuResp.Data == nil || len(feishuResp.Data.Items) == 0 {
		return "", nil
	}
	return *feishuResp.Data.Items[0].RecordId, nil
}

func uploadFeishuData(ctx context.Context, feishuData *Coding700FeishuData) (ret string, err error) {
	time.Sleep(1 * time.Second)
	Fields := make(map[string]any)
	switch {
	case feishuData.Coding700RepoData != nil:
		b, _ := json.Marshal(feishuData.Coding700RepoData)
		json.Unmarshal(b, &Fields)
	case feishuData.Coding700PromptData != nil:
		b, _ := json.Marshal(feishuData.Coding700PromptData)
		json.Unmarshal(b, &Fields)
	case feishuData.Coding700RolloutData != nil:
		b, _ := json.Marshal(feishuData.Coding700RolloutData)
		json.Unmarshal(b, &Fields)
	default:
		return "", fmt.Errorf("不支持的记录类型")
	}

	if feishuData.RecordID == "" {
		feishuResp, err := addFeishuRecord(ctx, Fields)
		if err != nil {
			fmt.Println(larkcore.Prettify(feishuResp))
			return "", fmt.Errorf("添加飞书多维表格记录失败: %w", err)
		}
		feishuData.RecordID = *feishuResp.Data.Record.RecordId
		return feishuData.RecordID, nil
	} else {
		feishuResp, err := updateFeishuRecord(ctx, feishuData.RecordID, Fields)
		if err != nil {
			fmt.Println(larkcore.Prettify(feishuResp))
			return "", fmt.Errorf("更新飞书多维表格记录失败: %w", err)
		}
		return feishuData.RecordID, nil
	}
}

func addFeishuRecord(ctx context.Context, Fields map[string]any) (resp *larkbitable.CreateAppTableRecordResp, err error) {
	time.Sleep(1 * time.Second)
	// 创建请求对象
	req := larkbitable.NewCreateAppTableRecordReqBuilder().
		AppToken(feishuDocAppToken).
		TableId(feishuDocTableId).
		AppTableRecord(larkbitable.NewAppTableRecordBuilder().
			Fields(Fields).
			Build()).
		Build()
	resp, err = feishuCloudDocBusiness.BaseTablesBusiness.CreateBaseTables(ctx, req)

	// fmt.Println(larkcore.Prettify(resp))
	return
}

func updateFeishuRecord(ctx context.Context, recordId string, Fields map[string]any) (resp *larkbitable.UpdateAppTableRecordResp, err error) {
	time.Sleep(1 * time.Second)
	// 创建请求对象
	req := larkbitable.NewUpdateAppTableRecordReqBuilder().
		AppToken(feishuDocAppToken).
		TableId(feishuDocTableId).
		RecordId(recordId).
		// UserIdType(`open_id`).
		// IgnoreConsistencyCheck(true).
		AppTableRecord(larkbitable.NewAppTableRecordBuilder().
			Fields(Fields).
			Build()).
		Build()
	resp, err = feishuCloudDocBusiness.BaseTablesBusiness.UpdateBaseTables(ctx, req)

	// fmt.Println(larkcore.Prettify(resp))
	return
}
