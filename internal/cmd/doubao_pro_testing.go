package cmd // 包名=目录名

import (
	"context"
	"fmt"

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
		getTask(ctx)
	case "update":
		updateTask(ctx)
	default:
		fmt.Printf("未知命令: %s\n", action)
		fmt.Println("可用命令: get, update")
	}

}

func getTask(ctx context.Context) {
	// 创建请求对象
	req := larkbitable.NewSearchAppTableRecordReqBuilder().
		AppToken(FeishuDocAppToken).
		TableId(FeishuDocTableId).
		// UserIdType(``).
		// PageToken(``).
		PageSize(10).
		Body(larkbitable.NewSearchAppTableRecordReqBodyBuilder().
			ViewId(FeishuDocViewId).
			// FieldNames([]string{`字段1`, `字段2`}).
			// Sort([]*larkbitable.Sort{
			// 	larkbitable.NewSortBuilder().
			// 		FieldName(`多行文本`).
			// 		Desc(true).
			// 		Build(),
			// }).
			Filter(&larkbitable.FilterInfo{
				Conjunction: &string(`and`),
				Conditions: []*larkbitable.Condition{
					{
						FieldName: &string(`作业人飞书账号`),
						Operator:  &string(`is`),
						Value:     []string{`ou_8ba15f1ac045cca7d993b572471ca996`},
					},
				},
			}).
			// AutomaticFields().
			Build()).
		Build()
	resp, err := feishuCloudDocBusiness.BaseTablesBusiness.SearchBaseTables(ctx, req)
	if err != nil {
		return
	}
	fmt.Println(larkcore.Prettify(resp))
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
