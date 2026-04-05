package cmd // 包名=目录名

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	feishuCloudDocBusiness "github.com/armylong/armylong-go/internal/business/feishu/cloud_doc"
	larkcore "github.com/larksuite/oapi-sdk-go/v3/core"
	larkbitable "github.com/larksuite/oapi-sdk-go/v3/service/bitable/v1"
	"github.com/spf13/cobra"
)

const (
	FeishuDocAppToken = `CE3BwYISBiEG4KkG04UcTfr6nRh`
	FeishuDocTableId  = `tbliWHNKeW9dcQnw`
	FeishuDocViewId   = `vewGNON9rb`
)

const (
	WorkHome  = `/root/works/doubao_testing`
	WorkSpace = WorkHome + `/works`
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
	TableFieldNameOpenId        string = `作业人飞书账号`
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

var saveFields = []string{
	TableFieldNameSpMemory,
	TableFieldNameContext,
	TableFieldNameLevel1,
	TableFieldNameLevel2,
	TableFieldNamePrompt,
	TableFieldNameResponse,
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
	case "get":
		createWorksHandler(ctx)
	case "update":
		updateTask(ctx)
	default:
		fmt.Printf("未知命令1: %s\n", action)
		fmt.Println("可用命令: get, update")
	}

}

// 循环拉取并创建新工作
func createWorksHandler(ctx context.Context) {
	for {
		createWorks(ctx)
		time.Sleep(10 * time.Second)
		fmt.Println()
	}
}

// 一次性拉取并创建新工作
func createWorks(ctx context.Context) {
	// 读取飞书多维表格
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
		saveData := make(map[string]any)
		for _, field := range saveFields {
			saveData[field] = item.Fields[field]
		}
		itemJson, err := json.MarshalIndent(saveData, "", "  ")
		if err != nil {
			fmt.Println(err.Error())
			return
		}
		err = os.WriteFile(workDir+"/work_data.json", itemJson, 0644)
		if err != nil {
			fmt.Println(err.Error())
			return
		}
		fmt.Printf("✓ 工作目录创建成功: %v 已创建 work_data.json 文件\n", workDir)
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
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, fmt.Errorf("响应为空")
	}
	// fmt.Println(larkcore.Prettify(resp))
	return resp, nil
}

func updateTask(ctx context.Context) {
	recordId := "recvfHRdZHYyXb"
	// 创建请求对象
	req := larkbitable.NewUpdateAppTableRecordReqBuilder().
		AppToken(FeishuDocAppToken).
		TableId(FeishuDocTableId).
		RecordId(recordId).
		// UserIdType(`open_id`).
		// IgnoreConsistencyCheck(true).
		AppTableRecord(larkbitable.NewAppTableRecordBuilder().
			Fields(map[string]any{`正确性`: `1`, `完整性`: `2`}).
			Build()).
		Build()
	resp, err := feishuCloudDocBusiness.BaseTablesBusiness.UpdateBaseTables(ctx, req)
	if err != nil {
		return
	}
	fmt.Println(larkcore.Prettify(resp))
}
