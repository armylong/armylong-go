package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"

	configWork "github.com/armylong/armylong-go/internal/common/config"
	larkbitable "github.com/larksuite/oapi-sdk-go/v3/service/bitable/v1"
	"github.com/urfave/cli/v2"
)

// Bad Pattern评测命令
type badPatternTestingCmd struct {
	feishuDocAppToken string
	feishuDocTableId  string
	feishuDocViewId   string
	feishuOpenId      string

	workHome string

	downloadFields       []string
	uploadFields         []string
	uploadRequiredFields []string

	tableFieldNameId        string
	tableFieldNameUid       string
	tableFieldNameQueueName string
	tableFieldNameAssignee  string
	tableFieldNameLevel1    string
	tableFieldNameLevel2    string
	tableFieldNameSubType   string
	tableFieldNameDetail    string
	tableFieldNameRemark    string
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

// Bad Pattern评测入口，按action分发
func (d *badPatternTestingCmd) BadPatternTestingHandler(c *cli.Context) error {
	ctx := c.Context
	action := ""
	if c.NArg() > 0 {
		action = c.Args().Get(0)
	}

	workPath := c.String("work_path")
	if workPath == "" {
		workPath = d.workHome
	}
	questionId := c.String("question_id")

	switch action {
	case "download":
		d.downloadWorks(ctx, questionId)
	case "upload":
		d.uploadWorks(ctx)
	case "format_work":
		d.formatWorks(ctx, workPath)
	case "while_format_work":
		d.whileFormatWorks(ctx, questionId, workPath)
	default:
		fmt.Printf("未知命令: %s\n", action)
		fmt.Println("可用命令: download, upload, format_work, while_format_work")
	}
	return nil
}

// 循环格式化工作产出
func (d *badPatternTestingCmd) whileFormatWorks(ctx context.Context, questionId, workPath string) {
	for {
		d.formatWorks(ctx, workPath)
		time.Sleep(1 * time.Second)
	}
}

// 格式化工作产出，解析初始文件并生成标准work.json
func (d *badPatternTestingCmd) formatWorks(ctx context.Context, workSpace string) {
	entries, err := os.ReadDir(workSpace)
	if err != nil {
		fmt.Printf("工作目录不存在 %s: %v\n", workSpace, err)
		return
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		subdirPath := filepath.Join(workSpace, entry.Name())
		subEntries, _err := os.ReadDir(subdirPath)
		if _err != nil {
			fmt.Printf("%s 读取子目录 %s 失败: %v\n", subdirPath, subdirPath, _err)
			return
		}
		if len(subEntries) == 0 {
			fmt.Printf("%s 为空, 跳过\n", subdirPath)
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
			if !subEntry.IsDir() && subEntry.Name() == configWork.WorkDoneFileName {
				workDoneFilePath = filepath.Join(subdirPath, subEntry.Name())
			}

			if !subEntry.IsDir() && subEntry.Name() == configWork.WorkFileName {
				workFilePath = filepath.Join(subdirPath, subEntry.Name())
			}

			if !subEntry.IsDir() && subEntry.Name() == `work_init.json` {
				workInitFilePath = filepath.Join(subdirPath, subEntry.Name())
			}
		}
		if workDoneFilePath != "" {
			continue
		}
		if workInitFilePath == "" {
			fmt.Printf("%s 不包含初始工作产出文件, 不能上传\n", subdirPath)
			continue
		}

		workInitData, err := os.ReadFile(workInitFilePath)
		if err != nil {
			fmt.Println(err.Error())
			continue
		}

		if len(workInitData) == 0 {
			fmt.Printf("%s 初始工作产出文件为空, 跳过\n", subdirPath)
			continue
		}

		re := regexp.MustCompile("(?m)^```\\w*")
		workInitData = re.ReplaceAll(workInitData, []byte(""))

		var workInitMap map[string]any
		err = json.Unmarshal(workInitData, &workInitMap)
		if err != nil {
			fmt.Printf("%s 初始工作产出文件解析失败: %v, err:%v\n", subdirPath, workInitData, err)
			continue
		}

		dataList := workInitMap["Data"].([]any)
		dataItem := dataList[0]
		dataItemMap, ok := dataItem.(map[string]any)
		if !ok {
			fmt.Printf("%s dataItem 类型断言失败: %v\n", subdirPath, dataItem)
			continue
		}
		contentStr := dataItemMap["Content"].(string)

		var data map[string]any
		err = json.Unmarshal([]byte(contentStr), &data)
		if err != nil {
			fmt.Printf("%s 初始工作产出文件解析失败: %v, err:%v\n", subdirPath, workInitData, err)
			continue
		}
		prompt_meta := data["prompt_meta"].(map[string]any)
		prompt_meta["inputs"] = ""
		data["prompt_meta"] = prompt_meta

		contentBytes, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			fmt.Printf("%s 格式化工作产出文件解析失败: %v, err:%v\n", subdirPath, workInitData, err)
			continue
		}

		workFilePath = filepath.Join(subdirPath, configWork.WorkFileName)
		err = os.WriteFile(workFilePath, contentBytes, 0644)
		if err != nil {
			fmt.Printf("%s 写入格式化后的工作产出文件失败: %v, err:%v\n", subdirPath, workFilePath, err)
			continue
		}

		err = os.Remove(workInitFilePath)
		if err != nil {
			fmt.Printf("%s 删除初始工作产出文件失败: %v\n", subdirPath, err)
			continue
		}

		workDoneFilePath = filepath.Join(subdirPath, configWork.WorkDoneFileName)
		err = os.WriteFile(workDoneFilePath, []byte("1"), 0644)
		if err != nil {
			fmt.Printf("%s 写入格式化后的工作产出完毕标记文件失败: %v, err:%v\n", subdirPath, workDoneFilePath, err)
			continue
		}

		fmt.Printf("%s 已格式化\n", subdirPath)
	}
}

// 从飞书下载指定题目的评测数据
func (d *badPatternTestingCmd) downloadWorks(ctx context.Context, questionId string) {
	workSpace := d.workHome + `/works`

	if questionId == "" {
		fmt.Println("错误: question_id 不能为空")
		return
	}

	// feishuResp, err := feishuCloudDocBusiness.BaseTablesBusiness.SearchBaseTables(ctx, 1, larkbitable.NewSearchAppTableRecordReqBuilder().
	// 	AppToken(d.feishuDocAppToken).
	// 	TableId(d.feishuDocTableId).
	// 	PageSize(10).
	// 	Body(larkbitable.NewSearchAppTableRecordReqBodyBuilder().
	// 		ViewId(d.feishuDocViewId).
	// 		Filter(&larkbitable.FilterInfo{
	// 			Conjunction: &configWork.ConjunctionAnd,
	// 			Conditions:  d.getQuestionWorksFilter(questionId),
	// 		}).
	// 		Build()).Build())
	feishuResp := &larkbitable.SearchAppTableRecordResp{}
	err := errors.New("sdk调用都删掉了, 以后都走飞书接口")
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	if feishuResp == nil || feishuResp.Data == nil {
		fmt.Println("返回数据为空")
		return
	}
	if len(feishuResp.Data.Items) == 0 {
		fmt.Println("未完成的工作数量为0")
		return
	} else if len(feishuResp.Data.Items) > 1 {
		fmt.Println("未完成的工作数量大于1")
		return
	}
	fieldsMap := feishuResp.Data.Items[0].Fields
	queueName := fieldsMap[`队列名称`].(string)
	questionSpaceName := fmt.Sprintf("%s---%s", queueName, questionId)
	questionSpacePath := filepath.Join(workSpace, questionSpaceName)
	if _, err := os.Stat(questionSpacePath); os.IsNotExist(err) {
		err = os.MkdirAll(questionSpacePath, 0755)
		if err != nil {
			fmt.Printf("%s 创建题目目录失败: %v\n", questionSpacePath, err)
			return
		}
	}

	d.formatWorks(ctx, questionSpacePath)

	fieldsJson, _err := json.MarshalIndent(fieldsMap, "", "  ")
	if _err != nil {
		fmt.Printf("解析记录 %s 失败: %v\n", questionId, _err)
		return
	}
	qaFilePath := filepath.Join(questionSpacePath, `qa.json`)
	err = os.WriteFile(qaFilePath, fieldsJson, 0644)
	if err != nil {
		fmt.Printf("%s 写入qa.json文件失败: %v\n", qaFilePath, err)
		return
	}

	fmt.Printf("%s 已创建qa.json文件\n", qaFilePath)
}

// 上传评测结果到飞书
func (d *badPatternTestingCmd) uploadWorks(ctx context.Context) {
	// workBusiness.CreateBusiness.WorkHome = d.workHome
	// workBusiness.CreateBusiness.UploadFields = d.uploadFields
	// workBusiness.CreateBusiness.UploadRequiredFields = d.uploadRequiredFields
	// workBusiness.CreateBusiness.FeishuDocAppToken = d.feishuDocAppToken
	// workBusiness.CreateBusiness.FeishuDocTableId = d.feishuDocTableId
	// workBusiness.CreateBusiness.FeishuDocViewId = d.feishuDocViewId

	// err := workBusiness.CreateBusiness.CreateWorks(ctx, 1)
	err := errors.New("任务模块删掉了, 以后都走飞书接口")
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println()
}

// 构建题目筛选条件
func (d *badPatternTestingCmd) getQuestionWorksFilter(questionId string) []*larkbitable.Condition {
	return []*larkbitable.Condition{
		{
			FieldName: &d.tableFieldNameId,
			Operator:  &configWork.OperatorIs,
			Value:     []string{questionId},
		},
	}
}
