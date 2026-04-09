package cmd

import (
	"context"
	"fmt"

	workBusiness "github.com/armylong/armylong-go/internal/business/work"
	larkbitable "github.com/larksuite/oapi-sdk-go/v3/service/bitable/v1"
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

	BadPatternTestingCmd.uploadFields = []string{}

	BadPatternTestingCmd.uploadRequiredFields = []string{}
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
	default:
		fmt.Printf("未知命令1: %s\n", action)
		fmt.Println("可用命令: download, upload")
	}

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
	workBusiness.UploadBusiness.WorkHome = d.workHome
	workBusiness.UploadBusiness.UploadFields = d.uploadFields
	workBusiness.UploadBusiness.UploadRequiredFields = d.uploadRequiredFields
	workBusiness.UploadBusiness.FeishuDocAppToken = d.feishuDocAppToken
	workBusiness.UploadBusiness.FeishuDocTableId = d.feishuDocTableId
	workBusiness.UploadBusiness.FeishuDocViewId = d.feishuDocViewId
	workBusiness.UploadBusiness.FilterConditions = d.getUncompletedWorksFilter()

	err := workBusiness.UploadBusiness.UploadWorks(ctx)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println()
}

// 获取未完成工作
func (d *badPatternTestingCmd) getUncompletedWorksFilter() []*larkbitable.Condition {
	return []*larkbitable.Condition{}
}
