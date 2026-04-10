package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	workBusiness "github.com/armylong/armylong-go/internal/business/work"
	configWork "github.com/armylong/armylong-go/internal/common/config"
	"github.com/spf13/cobra"
)

type badPatternTestingCmd struct {
	feishuDocAppToken string
	feishuDocTableId  string
	feishuDocViewId   string
	feishuOpenId      string

	workHome string

	downloadFields       []string // 下载字段
	uploadFields         []string // 上传字段
	uploadRequiredFields []string // 上传必填字段

	// (*(*(*feishuResp).Data).Items[0]).Fields["题目ID"]
	// (*(*(*feishuResp).Data).Items[0]).Fields["UID"]
	// (*(*(*feishuResp).Data).Items[0]).Fields["队列名称"]
	// (*(*(*feishuResp).Data).Items[0]).Fields["作业人"]
	// (*(*(*feishuResp).Data).Items[0]).Fields["一级bad pattern"]
	// (*(*(*feishuResp).Data).Items[0]).Fields["二级bad pattern"]
	// (*(*(*feishuResp).Data).Items[0]).Fields["细分错误类型"]
	// (*(*(*feishuResp).Data).Items[0]).Fields["详细问题说明"]
	// (*(*(*feishuResp).Data).Items[0]).Fields["备注"]
	tableFieldNameId        string // 题目ID
	tableFieldNameUid       string // UID
	tableFieldNameQueueName string // 队列名称
	tableFieldNameAssignee  string // 作业人
	tableFieldNameLevel1    string // 一级bad pattern
	tableFieldNameLevel2    string // 二级bad pattern
	tableFieldNameSubType   string // 细分错误类型
	tableFieldNameDetail    string // 详细问题说明
	tableFieldNameRemark    string // 备注
}

var BadPatternTestingCmd = &badPatternTestingCmd{}

func init() {
	BadPatternTestingCmd.feishuDocAppToken = `HOZ6bokQraoTrxsq7twcNUXfnqb`
	BadPatternTestingCmd.feishuDocTableId = `tblDTkOCezVO7gAI`
	BadPatternTestingCmd.feishuDocViewId = `vew551hZDC`
	BadPatternTestingCmd.feishuOpenId = `ou_8ba15f1ac045cca7d993b572471ca996`

	BadPatternTestingCmd.workHome = `/root/works/bad-pattern`

	BadPatternTestingCmd.tableFieldNameId = `题目ID`
	BadPatternTestingCmd.tableFieldNameUid = `UID`
	BadPatternTestingCmd.tableFieldNameQueueName = `队列名称`
	BadPatternTestingCmd.tableFieldNameAssignee = `作业人`
	BadPatternTestingCmd.tableFieldNameLevel1 = `一级bad pattern`
	BadPatternTestingCmd.tableFieldNameLevel2 = `二级bad pattern`
	BadPatternTestingCmd.tableFieldNameSubType = `细分错误类型`
	BadPatternTestingCmd.tableFieldNameDetail = `详细问题说明`
	BadPatternTestingCmd.tableFieldNameRemark = `备注`

	BadPatternTestingCmd.downloadFields = []string{
		BadPatternTestingCmd.tableFieldNameId,
		BadPatternTestingCmd.tableFieldNameUid,
		BadPatternTestingCmd.tableFieldNameQueueName,
		BadPatternTestingCmd.tableFieldNameAssignee,
		BadPatternTestingCmd.tableFieldNameLevel1,
		BadPatternTestingCmd.tableFieldNameLevel2,
		BadPatternTestingCmd.tableFieldNameSubType,
		BadPatternTestingCmd.tableFieldNameDetail,
		BadPatternTestingCmd.tableFieldNameRemark,
	}

	BadPatternTestingCmd.uploadFields = []string{
		BadPatternTestingCmd.tableFieldNameId,
		BadPatternTestingCmd.tableFieldNameUid,
		BadPatternTestingCmd.tableFieldNameQueueName,
		BadPatternTestingCmd.tableFieldNameAssignee,
		BadPatternTestingCmd.tableFieldNameLevel1,
		BadPatternTestingCmd.tableFieldNameLevel2,
		BadPatternTestingCmd.tableFieldNameSubType,
		BadPatternTestingCmd.tableFieldNameDetail,
	}

	BadPatternTestingCmd.uploadRequiredFields = []string{
		BadPatternTestingCmd.tableFieldNameId,
		BadPatternTestingCmd.tableFieldNameUid,
		BadPatternTestingCmd.tableFieldNameQueueName,
		BadPatternTestingCmd.tableFieldNameAssignee,
		BadPatternTestingCmd.tableFieldNameLevel1,
		BadPatternTestingCmd.tableFieldNameLevel2,
		BadPatternTestingCmd.tableFieldNameSubType,
		BadPatternTestingCmd.tableFieldNameDetail,
	}
}

// DemoHandler demo命令执行逻辑
// go run main.go demo 张三 -m "测试消息" -e -a 25 -H 篮球 -H 编程
func (d *badPatternTestingCmd) BadPatternTestingHandler(cmd *cobra.Command, args []string) {
	ctx := cmd.Context()
	action := ""
	if len(args) > 0 {
		action = args[0]
	}

	switch action {
	case "download":
		// go run /root/code/stepBYstep/goCode/armylong-go/main.go bad_pattern_testing download
		d.downloadWorks(ctx)
	case "upload":
		// go run /root/code/stepBYstep/goCode/armylong-go/main.go bad_pattern_testing upload
		d.uploadWorks(ctx)
	case "format_work":
		d.formatWorks(ctx)
	default:
		fmt.Printf("未知命令1: %s\n", action)
		fmt.Println("可用命令: download, upload")
	}

}

func (d *badPatternTestingCmd) formatWorks(ctx context.Context) {

	workSpace := d.workHome + `/works`
	// 获取所有题目下初始work_init.json文件并格式化
	// 查找工作目录下的所有题目目录
	entries, err := os.ReadDir(workSpace)
	if err != nil {
		fmt.Printf("工作目录不存在 %s: %v\n", workSpace, err)
		return
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		// fmt.Printf("题目目录: %s\n", entry.Name())
		subdirPath := filepath.Join(workSpace, entry.Name())
		subEntries, _err := os.ReadDir(subdirPath)
		if _err != nil {
			fmt.Printf("%s 读取子目录 %s 失败: %v\n", subdirPath, subdirPath, _err)
			return
		}
		if len(subEntries) == 0 {
			fmt.Printf("%s 为空, 跳过\n", subdirPath)
			// 创建work_init.json空文件
			workInitFilePath := filepath.Join(subdirPath, `work_init.json`)
			err = os.WriteFile(workInitFilePath, nil, 0644)
			if err != nil {
				fmt.Printf("%s 创建work_init.json文件失败: %v\n", subdirPath, err)
				continue
			}
			continue
		}

		workDoneFilePath := ""
		workFilePath := ""
		workInitFilePath := ""
		for _, subEntry := range subEntries {
			// 是否有工作产出完毕标记文件
			if !subEntry.IsDir() && subEntry.Name() == configWork.WorkDoneFileName {
				workDoneFilePath = filepath.Join(subdirPath, subEntry.Name())
			}

			// 是否有工作产出文件
			if !subEntry.IsDir() && subEntry.Name() == configWork.WorkFileName {
				workFilePath = filepath.Join(subdirPath, subEntry.Name())
			}

			// 是否有工作产出初始文件
			if !subEntry.IsDir() && subEntry.Name() == `work_init.json` {
				workInitFilePath = filepath.Join(subdirPath, subEntry.Name())
			}
		}
		// 有工作产出完毕标记文件, 则跳过
		if workDoneFilePath != "" {
			// fmt.Printf("%s 已格式化过, 有完成标记, 忽略\n", subdirPath)
			continue
		}
		// 没有工作产出初始文件, 则跳过
		if workInitFilePath == "" {
			fmt.Printf("%s 不包含初始工作产出文件, 不能上传\n", subdirPath)
			continue
		}

		// 读取工作产出初始文件
		workInitData, err := os.ReadFile(workInitFilePath)
		if err != nil {
			fmt.Println(err.Error())
			continue
		}

		// 转成map[string]any
		var workInitMap map[string]any
		err = json.Unmarshal(workInitData, &workInitMap)
		if err != nil {
			fmt.Printf("%s 初始工作产出文件解析失败: %v, err:%v\n", subdirPath, workInitData, err)
			continue
		}

		dataList := workInitMap["Data"].([]any)
		dataItem := dataList[0]
		// fmt.Println(dataItem)
		dataItemMap, ok := dataItem.(map[string]any)
		if !ok {
			fmt.Printf("%s dataItem 类型断言失败: %v\n", subdirPath, dataItem)
			continue
		}
		contentStr := dataItemMap["Content"].(string)
		// fmt.Println(contentStr)

		var data map[string]any
		err = json.Unmarshal([]byte(contentStr), &data)
		if err != nil {
			fmt.Printf("%s 初始工作产出文件解析失败: %v, err:%v\n", subdirPath, workInitData, err)
			continue
		}
		prompt_meta := data["prompt_meta"].(map[string]any)
		prompt_meta["inputs"] = ""
		data["prompt_meta"] = prompt_meta

		// data写入格式化后的workFilePath
		contentBytes, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			fmt.Printf("%s 格式化工作产出文件解析失败: %v, err:%v\n", subdirPath, workInitData, err)
			continue
		}

		// 写入格式化后的workFilePath
		workFilePath = filepath.Join(subdirPath, configWork.WorkFileName)
		err = os.WriteFile(workFilePath, contentBytes, 0644)
		if err != nil {
			fmt.Printf("%s 写入格式化后的工作产出文件失败: %v, err:%v\n", subdirPath, workFilePath, err)
			continue
		}

		// 写入格式化后的workDoneFilePath
		workDoneFilePath = filepath.Join(subdirPath, configWork.WorkDoneFileName)
		err = os.WriteFile(workDoneFilePath, []byte("1"), 0644)
		if err != nil {
			fmt.Printf("%s 写入格式化后的工作产出完毕标记文件失败: %v, err:%v\n", subdirPath, workDoneFilePath, err)
			continue
		}

		fmt.Printf("%s 已格式化\n", subdirPath)

	}
	fmt.Printf("全部工作目录已处理: %s\n", workSpace)
}

// 拉取并创建新工作
func (d *badPatternTestingCmd) downloadWorks(ctx context.Context) {
	workBusiness.DownloadBusiness.WorkHome = d.workHome
	workBusiness.DownloadBusiness.DownloadFields = d.downloadFields
	workBusiness.DownloadBusiness.FeishuDocAppToken = d.feishuDocAppToken
	workBusiness.DownloadBusiness.FeishuDocTableId = d.feishuDocTableId
	workBusiness.DownloadBusiness.FeishuDocViewId = d.feishuDocViewId
	// workBusiness.DownloadBusiness.FilterConditions = d.getUncompletedWorksFilter()

	err := workBusiness.DownloadBusiness.DownloadWorks(ctx)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println()
}

// 拉取并更新已完成的工作
func (d *badPatternTestingCmd) uploadWorks(ctx context.Context) {
	workBusiness.CreateBusiness.WorkHome = d.workHome
	workBusiness.CreateBusiness.UploadFields = d.uploadFields
	workBusiness.CreateBusiness.UploadRequiredFields = d.uploadRequiredFields
	workBusiness.CreateBusiness.FeishuDocAppToken = d.feishuDocAppToken
	workBusiness.CreateBusiness.FeishuDocTableId = d.feishuDocTableId
	workBusiness.CreateBusiness.FeishuDocViewId = d.feishuDocViewId

	err := workBusiness.CreateBusiness.CreateWorks(ctx)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println()
}
