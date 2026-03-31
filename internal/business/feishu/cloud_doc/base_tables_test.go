package cloud_doc

import (
	"context"
	"testing"

	cloudDocCs "github.com/armylong/armylong-go/internal/cs/feishu/cloud_doc"
)

var ctx = context.Background()

func Test_baseTablesBusiness_SearchBaseTables(t *testing.T) {
	BaseTablesBusiness.SearchBaseTables(ctx, &cloudDocCs.SearchBaseTablesRequest{
		AppToken: "ZFszben8BaPhvPscIbLcmKsZnYB",
		TableID:  "tbluYT98DikJIQp1",
		SearchBaseTablesUrlRequestParams: &cloudDocCs.SearchBaseTablesUrlRequestParams{
			PageSize: 1,
		},
	})
}

func Test_baseTablesBusiness_UpdateBaseTables(t *testing.T) {
	BaseTablesBusiness.UpdateBaseTables(ctx, &cloudDocCs.UpdateBaseTablesRequest{
		AppToken: "ZFszben8BaPhvPscIbLcmKsZnYB",
		TableID:  "tbluYT98DikJIQp1",
		RecordID: "recveSGMtiDhu0",
		UpdateBaseTablesUrlRequestJson: &cloudDocCs.UpdateBaseTablesUrlRequestJson{
			Fields: map[string]any{
				"非满分备注": "约束1:属于简单约束范畴，给2分；与 SWETraeAgent 约束1、Terminus2Agent 约束1 存在跨框架重复，核心都是\"探索输入目录结构\"，3个框架重复，CodeActAgent 排名第3，减2分，最低1分，最终得1分。\n约束2:属于简单约束范畴，给2分；与 SWETraeAgent 约束2 存在跨框架重复，核心都是\"查看输入文件样本数据\"，2个框架重复，CodeActAgent 排名第3，减2分，最低1分，最终得1分。\n约束6:属于简单约束范畴，给2分；与 SWETraeAgent 约束6 存在跨框架重复，核心都是\"验证输出文件完整性\"，2个框架重复，CodeActAgent 排名第3，减2分，最低1分，最终得1分。",
			},
		},
	})
}
