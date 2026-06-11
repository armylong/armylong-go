package feishu

import (
	"context"
	"fmt"
	"strings"

	cloudDocBiz "github.com/armylong/armylong-go/internal/business/feishu/cloud_doc"
	feishuCs "github.com/armylong/armylong-go/internal/cs/feishu"
	larkbitable "github.com/larksuite/oapi-sdk-go/v3/service/bitable/v1"
)

// FeishuBitableController 飞书多维表格远程操作
// 负责调用飞书API获取远程表格数据
type FeishuBitableController struct{}

// 列出数据表
// 根据app_token获取该多维表格下包含的所有数据表列表
func (c *FeishuBitableController) ActionListTables(ctx context.Context, req *feishuCs.ListRemoteTablesRequest) (*feishuCs.ListRemoteTablesResponse, error) {
	appToken := strings.TrimSpace(req.AppToken)
	if appToken == "" {
		return nil, fmt.Errorf("app_token不能为空")
	}

	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 100
	}

	larkReq := larkbitable.NewListAppTableReqBuilder().
		AppToken(appToken).
		PageSize(pageSize).
		Build()

	if req.PageToken != "" {
		larkReq = larkbitable.NewListAppTableReqBuilder().
			AppToken(appToken).
			PageSize(pageSize).
			PageToken(req.PageToken).
			Build()
	}

	resp, err := cloudDocBiz.BaseTablesBusiness.ListAppTables(ctx, larkReq)
	if err != nil {
		return nil, fmt.Errorf("获取远程数据表列表失败: %w", err)
	}

	result := &feishuCs.ListRemoteTablesResponse{}

	if resp.Data != nil {
		if resp.Data.HasMore != nil {
			result.HasMore = *resp.Data.HasMore
		}
		if resp.Data.PageToken != nil {
			result.PageToken = *resp.Data.PageToken
		}
		if resp.Data.Total != nil {
			result.Total = *resp.Data.Total
		}

		if resp.Data.Items != nil {
			result.Items = make([]feishuCs.RemoteTableItem, 0, len(resp.Data.Items))
			for _, item := range resp.Data.Items {
				tableItem := feishuCs.RemoteTableItem{}
				if item.TableId != nil {
					tableItem.TableId = *item.TableId
				}
				if item.Name != nil {
					tableItem.Name = *item.Name
				}
				if item.Revision != nil {
					tableItem.Revision = *item.Revision
				}
				result.Items = append(result.Items, tableItem)
			}
		}
	}

	return result, nil
}
