package cmd

import (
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
	workHome = "/Users/zhangzelong/works/coding700"
)

func Coding700Handler(c *cli.Context) error {
	return nil
}

func Coding700InitHandler(c *cli.Context) error {
	baseName := `base`
	if c.String(`base`) != "" {
		baseName = c.String(`base`)
	}
	projectName := c.String(`project`)

	if baseName == "" && projectName == "" {
		return fmt.Errorf("基础项目名称和项目名称不能为空")
	}

	if baseName != `` {
		return cpHandler(baseName)
	} else {
		repoNme := `repo`
		if c.String(`repo`) != "" {
			repoNme = c.String(`repo`)
		}
		return initHandler(projectName, repoNme)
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

	// 初始化git仓库: git init

	// 添加所有文件到git仓库: git add .

	// 提交所有文件到git仓库: git commit -m "first commit"

	// 推送本地仓库到github: gh repo create [projectName] --public --source=. --push

	// 删除所有容器 docker rm -f $(docker ps -aq)

	// 如果repoName不为空, 则构建镜像(构建前删除旧的同名镜像): docker build -t repo .

	// 启动五个docker容器
	// docker run -d -p 8001:80 -p 2221:22 --name 2221 [repoName]
	// docker run -d -p 8002:80 -p 2222:22 --name 2222 [repoName]
	// docker run -d -p 8003:80 -p 2223:22 --name 2223 [repoName]
	// docker run -d -p 8004:80 -p 2224:22 --name 2224 [repoName]
	// docker run -d -p 8005:80 -p 2225:22 --name 2225 [repoName]

	return nil
}
