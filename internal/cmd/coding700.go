package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/urfave/cli/v2"
)

const (
	workHome         = "/Users/zhangzelong/works/coding700"
	defaultImageName = "repo"
)

func Coding700Handler(c *cli.Context) error {
	return nil
}

func Coding700InitHandler(c *cli.Context) error {
	baseName := c.String(`base`)
	projectName := c.String(`project`)

	if baseName == "" && projectName == "" {
		return fmt.Errorf("基础项目名称和项目名称不能为空")
	}

	if baseName != `` {
		return cpHandler(baseName)
	} else {
		repoName := c.String(`repo`)
		return initHandler(projectName, repoName)
	}

	return nil
}

// 拷贝项目
func cpHandler(baseName string) error {
	// 拷贝 /Users/zhangzelong/works/coding700/[baseName] 到 coding700目录下, 命名格式: 20260516-01(年月日-序号, 从01开始, 检测目录里已存在则序号+1)
	srcDir := filepath.Join(workHome, baseName)
	if _, err := os.Stat(srcDir); os.IsNotExist(err) {
		return fmt.Errorf("源目录不存在: %s", srcDir)
	}

	dateStr := time.Now().Format("20060102")
	prefix := dateStr + "-"

	seq := 1
	entries, err := os.ReadDir(workHome)
	if err != nil {
		return fmt.Errorf("读取目录失败: %v", err)
	}
	var seqs []int
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, prefix) {
			parts := strings.SplitN(name, "-", 2)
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
	dstDir := filepath.Join(workHome, fmt.Sprintf("%s%02d", prefix, seq))
	cmd := exec.Command("cp", "-r", srcDir, dstDir)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("拷贝目录失败: %v, output: %s", err, string(output))
	}

	// 删除git标识
	gitDir := filepath.Join(dstDir, ".git")
	if _, err := os.Stat(gitDir); err == nil {
		os.RemoveAll(gitDir)
	}
	fmt.Printf("拷贝成功: %s -> %s\n", srcDir, dstDir)

	return nil
}

// 初始化项目
func initHandler(projectName string, repoName string) error {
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

	// 如果repoName不为空, 则构建镜像(构建前删除旧的同名镜像): docker build -t repo .
	if repoName != "" {
		exec.Command("docker", "rmi", "-f", repoName).Run()
	} else {
		repoName = defaultImageName
	}

	// 如果镜像不存在, 则构建
	if err := exec.Command("docker", "image", "inspect", repoName).Run(); err != nil {
		cmd = exec.Command("docker", "build", "-t", repoName, "-f", "Dockerfile.dev", ".")
		cmd.Dir = projectDir
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("docker build 失败: %v", err)
		}
		fmt.Printf("镜像构建成功: %s\n", repoName)
	} else {
		fmt.Printf("镜像已存在, 跳过构建: %s\n", repoName)
	}

	// 启动五个docker容器
	// docker run -d -p 8001:80 -p 2221:22 --name 2221 [repoName]
	// docker run -d -p 8002:80 -p 2222:22 --name 2222 [repoName]
	// docker run -d -p 8003:80 -p 2223:22 --name 2223 [repoName]
	// docker run -d -p 8004:80 -p 2224:22 --name 2224 [repoName]
	// docker run -d -p 8005:80 -p 2225:22 --name 2225 [repoName]
	containerNames := []string{}
	for i := 1; i <= 5; i++ {
		sshPort := 2220 + i
		httpPort := 8000 + i
		containerName := fmt.Sprintf("%d", sshPort)
		if output, err := exec.Command("docker", "run", "-d",
			"-p", fmt.Sprintf("%d:80", httpPort),
			"-p", fmt.Sprintf("%d:22", sshPort),
			"--name", containerName,
			repoName,
		).CombinedOutput(); err != nil {
			return fmt.Errorf("docker run %s 失败: %v, output: %s", containerName, err, string(output))
		}
		containerNames = append(containerNames, containerName)
		fmt.Printf("容器启动成功: %s (http=%d, ssh=%d)\n", containerName, httpPort, sshPort)
	}

	// 获取远程仓库url gh repo view armylong/20260516-01 --json url --jq .url
	remoteRepoUrl := ""
	cmd = exec.Command("gh", "repo", "view", "armylong/"+projectName, "--json", "url", "--jq", ".url")
	if output, err := cmd.CombinedOutput(); err == nil {
		remoteRepoUrl = strings.TrimSpace(string(output))
	}

	// 将重要数据写入到 projectDir 的 init.json中
	initJson := map[string]string{
		"project_name":      projectName,
		"remote_repo_url":   remoteRepoUrl,
		"docker_image":      repoName,
		"docker_containers": strings.Join(containerNames, ","),
	}
	jsonFile := filepath.Join(projectDir, "init.json")
	jsonData, err := json.MarshalIndent(initJson, "", "  ")
	if err != nil {
		return fmt.Errorf("写入init.json失败: %v", err)
	}
	if err = os.WriteFile(jsonFile, jsonData, 0644); err != nil {
		return fmt.Errorf("写入init.json失败: %v", err)
	}

	return nil
}
