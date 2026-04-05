package cloud_doc

import (
	"context"
	"fmt"
	"testing"

	cloudDocCs "github.com/armylong/armylong-go/internal/cs/feishu/cloud_doc"
	larkcore "github.com/larksuite/oapi-sdk-go/v3/core"
	larkbitable "github.com/larksuite/oapi-sdk-go/v3/service/bitable/v1"
)

var (
	ctx = context.Background()
	// coding-agent: ZFszben8BaPhvPscIbLcmKsZnYB
	// 个人: ILuUwysOfibyoNkw4Mhc1iUTnAO
	appToken = "ZFszben8BaPhvPscIbLcmKsZnYB"
	// coding-agent: tbluYT98DikJIQp1
	// 个人: tbloMzHnctA1HDTT
	tableId = "tbluYT98DikJIQp1"
	// coding-agent: recveSGMtiDhu0
	// 个人: rec277KENGL7Sd
	recordId = "recveSGMtiDhu0"
)

const (
	FeishuDocAppToken = `CE3BwYISBiEG4KkG04UcTfr6nRh`
	FeishuDocTableId  = `tbliWHNKeW9dcQnw`
	FeishuDocViewId   = `vewGNON9rb`
)

func Test_baseTablesBusiness_SearchBaseTables(t *testing.T) {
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
			// Filter(filter).
			// AutomaticFields().
			Build()).
		Build()
	resp, err := BaseTablesBusiness.SearchBaseTables(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(larkcore.Prettify(resp))
}

func Test_baseTablesBusiness_UpdateBaseTables(t *testing.T) {
	BaseTablesBusiness.UpdateBaseTables(ctx, &cloudDocCs.UpdateBaseTablesRequest{
		AppToken: appToken,
		TableID:  tableId,
		RecordID: recordId,
		UpdateBaseTablesUrlRequestJson: &cloudDocCs.UpdateBaseTablesUrlRequestJson{
			Fields: map[string]any{
				"非满分备注": "约束1:属于简单约束范畴，给2分；与 SWETraeAgent 约束1、Terminus2Agent 约束1 存在跨框架重复，核心都是\"探索输入目录结构\"，3个框架重复，CodeActAgent 排名第3，减2分，最低1分，最终得1分。\n约束2:属于简单约束范畴，给2分；与 SWETraeAgent 约束2 存在跨框架重复，核心都是\"查看输入文件样本数据\"，2个框架重复，CodeActAgent 排名第3，减2分，最低1分，最终得1分。\n约束6:属于简单约束范畴，给2分；与 SWETraeAgent 约束6 存在跨框架重复，核心都是\"验证输出文件完整性\"，2个框架重复，CodeActAgent 排名第3，减2分，最低1分，最终得1分。",
			},
		},
	})
}
