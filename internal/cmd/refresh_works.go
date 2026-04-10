package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	configWork "github.com/armylong/armylong-go/internal/common/config"
	"github.com/spf13/cobra"
)

func RefreshWorksHandler(cmd *cobra.Command, args []string) {

	worksPath := ""
	if len(args) > 0 {
		worksPath = args[0]
	} else {
		fmt.Println("错误: 请指定工作目录路径")
		return
	}

	sleepTime := 5 * time.Second

	for {
		entries, err := os.ReadDir(worksPath)
		if err != nil {
			fmt.Printf("工作目录不存在 %s: %v\n", worksPath, err)
			return
		}
		// fmt.Printf("工作目录 %s 子目录数量: %d\n", worksPath, len(entries))

		hasEmptyWork := false
		for _, entry := range entries {
			subdirPath := filepath.Join(worksPath, entry.Name())
			subEntries, err := os.ReadDir(subdirPath)
			if err != nil {
				fmt.Printf("读取子目录 %s 失败: %v\n", subdirPath, err)
				return
			}
			subEntryHasQaDone := false
			for _, subEntry := range subEntries {
				if !subEntry.IsDir() && subEntry.Name() == configWork.QaDoneFileName {
					subEntryHasQaDone = true
					break
				}
			}
			if !subEntryHasQaDone {
				hasEmptyWork = true
				break
			}

			if entry.IsDir() {
				subdirPath := filepath.Join(worksPath, entry.Name())
				subEntries, err := os.ReadDir(subdirPath)
				if err != nil {
					fmt.Printf("读取子目录 %s 失败: %v\n", subdirPath, err)
					return
				}
				if len(subEntries) == 0 {
					continue
				}
				subEntryHasQaDone := false
				for _, subEntry := range subEntries {
					if !subEntry.IsDir() && subEntry.Name() == "qa.done" {
						subEntryHasQaDone = true
						break
					}
				}
				if !subEntryHasQaDone {
					hasEmptyWork = true
					break
				}
			}
		}
		if hasEmptyWork {
			fmt.Printf("[%s] 任务刷新成功\n", time.Now().Format("2006-01-02 15:04:05"))
			break
		} else {
			time.Sleep(sleepTime)
		}
	}
}
