package cmd // 包名=目录名

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	feishuCloudDocBusiness "github.com/armylong/armylong-go/internal/business/feishu/cloud_doc"
	libraryUtils "github.com/armylong/go-library/utils"
	larkbitable "github.com/larksuite/oapi-sdk-go/v3/service/bitable/v1"
	"github.com/spf13/cobra"
)

const (
	FeishuDocAppToken = `CE3BwYISBiEG4KkG04UcTfr6nRh`
	FeishuDocTableId  = `tbliWHNKeW9dcQnw`
	FeishuDocViewId   = `vewGNON9rb`
)

const (
	WorkHome           = `/root/works/doubao_testing`
	WorkSpace          = WorkHome + `/works`
	WorkFileName       = `work_data.json`    // 工作数据文件名
	WorkingFileName    = `working_data.json` // 工作中数据文件名
	WorkFinishFileName = `work.finish`       // 工作完成标记文件名
)

// Filter.Conjunction 整体条件运算符
var (
	ConjunctionAnd string = `and`
)

// Filter.Conditions.Operator 单个条件运算符
var (
	OperatorIs             string = `is`             // 等于
	OperatorNot            string = `isNot`          // 不等于（不支持日期字段，了解如何查询日期字段，参考日期字段填写说明）
	OperatorContains       string = `contains`       // 包含（不支持日期字段）
	OperatorDoesNotContain string = `doesNotContain` // 不包含（不支持日期字段）
	OperatorIsEmpty        string = `isEmpty`        // 为空
	OperatorIsNotEmpty     string = `isNotEmpty`     // 不为空
	OperatorIsGreater      string = `isGreater`      // 大于
	OperatorIsGreaterEqual string = `isGreaterEqual` // 大于等于（不支持日期字段）
	OperatorIsLess         string = `isLess`         // 小于
	OperatorIsLessEqual    string = `isLessEqual`    // 小于等于（不支持日期字段）
	OperatorLike           string = `like`           // LIKE 运算符。暂未支持
	OperatorIn             string = `in`             // IN 运算符。暂未支持
)

// 表格字段名称
var (
	TableFieldNameOpenId string = `作业人飞书账号`

	TableFieldNameScore1        string = `需求理解`
	TableFieldNameScore2        string = `正确性`
	TableFieldNameScore3        string = `完整性`
	TableFieldNameScore4        string = `体验性`
	TableFieldNameScoreRemark   string = `备注`
	TableFieldNameScoreOptimize string = `优化建议`

	TableFieldNameSpMemory string = `SP_memory`                           // 系统提示词
	TableFieldNameContext  string = `context`                             // 上下文
	TableFieldNameLevel1   string = `message_intention_v4_offline_level1` // 一级分类
	TableFieldNameLevel2   string = `message_intention_v4_offline_level2` // 二级分类
	TableFieldNamePrompt   string = `prompt`                              // 用户的问题
	TableFieldNameResponse string = `response`                            // ai的回复
)

// 下载字段
var downloadFields = []string{
	TableFieldNameSpMemory,
	TableFieldNameContext,
	TableFieldNameLevel1,
	TableFieldNameLevel2,
	TableFieldNamePrompt,
	TableFieldNameResponse,
}

// 上传字段
var uploadFields = []string{
	TableFieldNameScore1,
	TableFieldNameScore2,
	TableFieldNameScore3,
	TableFieldNameScore4,
	TableFieldNameScoreRemark,
	TableFieldNameScoreOptimize,
}

// 上传必填字段
var uploadRequiredFields = []string{
	TableFieldNameScore1,
	TableFieldNameScore2,
	TableFieldNameScore3,
	TableFieldNameScore4,
	TableFieldNameScoreRemark,
}

// DemoHandler demo命令执行逻辑
// go run main.go demo 张三 -m "测试消息" -e -a 25 -H 篮球 -H 编程
func DoubaoProTestingHandler(cmd *cobra.Command, args []string) {
	ctx := cmd.Context()
	action := ""
	if len(args) > 0 {
		action = args[0]
	}

	switch action {
	case "download":
		// go run /root/code/stepBYstep/goCode/armylong-go/main.go doubao_pro_testing download
		downloadWorks(ctx)
	case "upload":
		// go run /root/code/stepBYstep/goCode/armylong-go/main.go doubao_pro_testing upload
		uploadWorks(ctx)
	default:
		fmt.Printf("未知命令1: %s\n", action)
		fmt.Println("可用命令: download, upload")
	}

}

// 拉取并创建新工作
func downloadWorks(ctx context.Context) {
	// 读取飞书多维表格中未完成的工作
	feishuResp, err := getFeishuUnfinishedWorks(ctx)
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	if feishuResp == nil || feishuResp.Data == nil {
		fmt.Println("返回数据为空")
		return
	}

	// 创建工作数据到工作目录(如果已存在工作目录则跳过)
	for _, item := range feishuResp.Data.Items {
		if item.RecordId == nil {
			fmt.Printf("记录ID为空: %v\n", item)
			return
		}
		recordId := *item.RecordId
		// 查看工作目录下是否存在该记录的工作目录
		workDir := WorkSpace + "/" + recordId
		if _, err := os.Stat(workDir); os.IsNotExist(err) {
			// 不存在则创建
			err = os.MkdirAll(workDir, 0755)
			if err != nil {
				fmt.Println(err.Error())
				return
			}
		} else {
			// 已存在则跳过
			fmt.Printf("工作目录已存在, 跳过: %v\n", workDir)
			continue
		}
		if item.Fields == nil {
			fmt.Printf("字段为空: %v\n", item)
			return
		}
		// 只保存指定字段
		downloadData := make(map[string]any)
		for _, field := range downloadFields {
			downloadData[field] = item.Fields[field]
		}
		itemJson, err := json.MarshalIndent(downloadData, "", "  ")
		if err != nil {
			fmt.Println(err.Error())
			return
		}
		err = os.WriteFile(workDir+"/"+WorkFileName, itemJson, 0644)
		if err != nil {
			fmt.Println(err.Error())
			return
		}
		fmt.Printf("✓ 工作目录创建成功: %v 已创建 %s 文件\n", workDir, WorkFileName)
	}
	// fmt.Println(feishuResp)

}

// 获取未完成的工作
func getFeishuUnfinishedWorks(ctx context.Context) (res *larkbitable.SearchAppTableRecordResp, err error) {

	req := larkbitable.NewSearchAppTableRecordReqBuilder().
		AppToken(FeishuDocAppToken).
		TableId(FeishuDocTableId).
		PageSize(10).
		Body(larkbitable.NewSearchAppTableRecordReqBodyBuilder().
			ViewId(FeishuDocViewId).
			Filter(&larkbitable.FilterInfo{
				Conjunction: &ConjunctionAnd,
				Conditions: []*larkbitable.Condition{
					{
						FieldName: &TableFieldNameOpenId,
						Operator:  &OperatorIs,
						Value:     []string{`ou_8ba15f1ac045cca7d993b572471ca996`},
					},
					{
						FieldName: &TableFieldNameScore1,
						Operator:  &OperatorIsEmpty,
						Value:     []string{},
					},
					{
						FieldName: &TableFieldNameScore2,
						Operator:  &OperatorIsEmpty,
						Value:     []string{},
					},
					{
						FieldName: &TableFieldNameScore3,
						Operator:  &OperatorIsEmpty,
						Value:     []string{},
					},
					{
						FieldName: &TableFieldNameScore4,
						Operator:  &OperatorIsEmpty,
						Value:     []string{},
					},
					{
						FieldName: &TableFieldNameScoreRemark,
						Operator:  &OperatorIsEmpty,
						Value:     []string{},
					},
				},
			}).
			Build()).
		Build()
	resp, err := feishuCloudDocBusiness.BaseTablesBusiness.SearchBaseTables(ctx, req)
	// fmt.Println(larkcore.Prettify(resp))
	return resp, err
}

// 拉取并更新已完成的工作
func uploadWorks(ctx context.Context) {
	// 读取飞书多维表格中未完成的工作
	feishuResp, err := getFeishuUnfinishedWorks(ctx)
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	if feishuResp == nil || feishuResp.Data == nil {
		fmt.Println("返回数据为空")
		return
	}

	// 创建工作数据到工作目录(如果已存在工作目录则跳过)
	// 上传已完成的工作数据至飞书多维表格
	for _, item := range feishuResp.Data.Items {
		fmt.Printf("\n")
		if item.RecordId == nil {
			fmt.Printf("记录ID为空: %v\n", item)
			continue
		}
		recordId := *item.RecordId
		fmt.Printf("处理记录ID: %s\n", recordId)
		// 查看工作目录下是否存在该记录的工作目录
		workDir := WorkSpace + "/" + recordId
		if _, err := os.Stat(workDir); os.IsNotExist(err) {
			// 不存在则跳过
			fmt.Printf("工作目录不存在, 跳过: %v\n", workDir)
			continue
		}

		// 查看工作目录下是否存在该记录的工作文件
		workingFile := workDir + "/" + WorkingFileName
		if _, err := os.Stat(workingFile); os.IsNotExist(err) {
			// 不存在则跳过
			fmt.Printf("工作产出文件不存在, 跳过: %v\n", workingFile)
			continue
		}
		workFinishFile := workDir + "/" + WorkFinishFileName
		if _, err := os.Stat(workFinishFile); os.IsNotExist(err) {
			// 不存在则跳过
			fmt.Printf("工作完成标记文件不存在, 跳过: %v\n", workFinishFile)
			continue
		}

		// 读取工作产出文件
		workingData, err := os.ReadFile(workingFile)
		if err != nil {
			fmt.Println(err.Error())
			continue
		}
		// 转成map[string]any
		var workingDataMap map[string]any
		err = json.Unmarshal(workingData, &workingDataMap)
		if err != nil {
			fmt.Printf("工作产出文件解析失败: %v, err:%v\n", workingData, err)
			continue
		}

		uploadMap := make(map[string]any)
		var missingFields []string // 缺失字段
		for _, field := range uploadFields {
			if value, ok := workingDataMap[field]; !ok {
				// 如果字段不存在, 且是必填字段, 跳过
				if libraryUtils.InArray(field, uploadRequiredFields) {
					missingFields = append(missingFields, field)
					continue
				}
			} else {
				// 如果字段存在, 且是必填字段, 但值为空, 跳过
				if libraryUtils.InArray(field, uploadRequiredFields) && (value == nil || value == "") {
					missingFields = append(missingFields, field)
					continue
				} else {
					uploadMap[field] = value
				}
			}
		}

		if len(missingFields) > 0 {
			fmt.Printf("工作产出文件必填字段校验失败: %v, 跳过\n", missingFields)
			continue
		}

		_, err = uploadFeishuDoc(ctx, recordId, uploadMap)
		if err != nil {
			fmt.Printf("更新飞书多维表格记录字段失败: %v, err:%v\n", uploadMap, err)
			continue
		}
		fmt.Printf("✓ 工作 %v 已更新飞书多维表格记录字段: %v\n", recordId, uploadMap)
	}
	// fmt.Println(feishuResp)
}

// 更新飞书多维表格记录字段
func uploadFeishuDoc(ctx context.Context, recordId string, Fields map[string]any) (resp *larkbitable.UpdateAppTableRecordResp, err error) {
	// 创建请求对象
	req := larkbitable.NewUpdateAppTableRecordReqBuilder().
		AppToken(FeishuDocAppToken).
		TableId(FeishuDocTableId).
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
