package cmd // 包名=目录名

import (
	"context"
	"fmt"

	workBusiness "github.com/armylong/armylong-go/internal/business/work"
	configWork "github.com/armylong/armylong-go/internal/common/config"
	larkbitable "github.com/larksuite/oapi-sdk-go/v3/service/bitable/v1"
	"github.com/spf13/cobra"
)

const (
	FeishuDocAppToken = `CE3BwYISBiEG4KkG04UcTfr6nRh`
	FeishuDocTableId  = `tbliWHNKeW9dcQnw`
	FeishuDocViewId   = `vewGNON9rb`
	FeishuOpenId      = `ou_8ba15f1ac045cca7d993b572471ca996`
)

const (
	WorkHome = `/root/works/doubao_testing`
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
	workBusiness.DownloadBusiness.WorkHome = WorkHome
	workBusiness.DownloadBusiness.DownloadFields = downloadFields
	workBusiness.DownloadBusiness.FeishuDocAppToken = FeishuDocAppToken
	workBusiness.DownloadBusiness.FeishuDocTableId = FeishuDocTableId
	workBusiness.DownloadBusiness.FeishuDocViewId = FeishuDocViewId
	workBusiness.DownloadBusiness.FilterConditions = getUncompletedWorksFilter()

	err := workBusiness.DownloadBusiness.DownloadWorks(ctx)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println()
}

// 拉取并更新已完成的工作
func uploadWorks(ctx context.Context) {
	workBusiness.UploadBusiness.WorkHome = WorkHome
	workBusiness.UploadBusiness.UploadFields = uploadFields
	workBusiness.UploadBusiness.UploadRequiredFields = uploadRequiredFields
	workBusiness.UploadBusiness.FeishuDocAppToken = FeishuDocAppToken
	workBusiness.UploadBusiness.FeishuDocTableId = FeishuDocTableId
	workBusiness.UploadBusiness.FeishuDocViewId = FeishuDocViewId
	workBusiness.UploadBusiness.FilterConditions = getUncompletedWorksFilter()

	err := workBusiness.UploadBusiness.UploadWorks(ctx)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println()
}

// 获取未完成工作
func getUncompletedWorksFilter() []*larkbitable.Condition {
	return []*larkbitable.Condition{
		{
			FieldName: &TableFieldNameOpenId,
			Operator:  &configWork.OperatorIs,
			Value:     []string{FeishuOpenId},
		},
		{
			FieldName: &TableFieldNameScore1,
			Operator:  &configWork.OperatorIsEmpty,
			Value:     []string{},
		},
		{
			FieldName: &TableFieldNameScore2,
			Operator:  &configWork.OperatorIsEmpty,
			Value:     []string{},
		},
		{
			FieldName: &TableFieldNameScore3,
			Operator:  &configWork.OperatorIsEmpty,
			Value:     []string{},
		},
		{
			FieldName: &TableFieldNameScore4,
			Operator:  &configWork.OperatorIsEmpty,
			Value:     []string{},
		},
		{
			FieldName: &TableFieldNameScoreRemark,
			Operator:  &configWork.OperatorIsEmpty,
			Value:     []string{},
		},
	}
}
