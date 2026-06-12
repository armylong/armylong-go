package feishu

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	cloudDocBiz "github.com/armylong/armylong-go/internal/business/feishu/cloud_doc"
	feishuCs "github.com/armylong/armylong-go/internal/cs/feishu"
	larkbitable "github.com/larksuite/oapi-sdk-go/v3/service/bitable/v1"
)

type FeishuBusiness struct{}

var Business = &FeishuBusiness{}

// 飞书多维表格通用代理
// 根据action分发到cloud_doc的SDK方法，响应原始JSON透传
func (b *FeishuBusiness) ProxyFeishu(ctx context.Context, req *feishuCs.BitableProxyRequest) (*feishuCs.BitableProxyResponse, error) {
	switch req.Action {
	case "listTables":
		appToken := getParam(req.PathParams, "app_token")
		if appToken == "" {
			return nil, fmt.Errorf("app_token不能为空")
		}
		larkReq := larkbitable.NewListAppTableReqBuilder().
			AppToken(appToken).
			PageSize(getIntParam(req.Query, "page_size", 100)).
			Build()
		if v := getParam(req.Query, "page_token"); v != "" {
			larkReq = larkbitable.NewListAppTableReqBuilder().
				AppToken(appToken).
				PageSize(getIntParam(req.Query, "page_size", 100)).
				PageToken(v).
				Build()
		}
		resp, err := cloudDocBiz.BaseTablesBusiness.ListAppTables(ctx, larkReq)
		if err != nil {
			return nil, err
		}
		return marshalResp(resp.Data)

	case "listFields":
		appToken := getParam(req.PathParams, "app_token")
		tableId := getParam(req.PathParams, "table_id")
		if appToken == "" {
			return nil, fmt.Errorf("app_token不能为空")
		}
		if tableId == "" {
			return nil, fmt.Errorf("table_id不能为空")
		}
		larkReq := larkbitable.NewListAppTableFieldReqBuilder().
			AppToken(appToken).
			TableId(tableId).
			PageSize(getIntParam(req.Query, "page_size", 100)).
			Build()
		if v := getParam(req.Query, "page_token"); v != "" {
			larkReq = larkbitable.NewListAppTableFieldReqBuilder().
				AppToken(appToken).
				TableId(tableId).
				PageSize(getIntParam(req.Query, "page_size", 100)).
				PageToken(v).
				Build()
		}
		resp, err := cloudDocBiz.BaseTablesBusiness.BaseTableFieldsList(ctx, larkReq)
		if err != nil {
			return nil, err
		}
		return marshalResp(resp.Data)

	case "searchRecords":
		appToken := getParam(req.PathParams, "app_token")
		tableId := getParam(req.PathParams, "table_id")
		if appToken == "" {
			return nil, fmt.Errorf("app_token不能为空")
		}
		if tableId == "" {
			return nil, fmt.Errorf("table_id不能为空")
		}
		// 构建请求体，直接反序列化到SDK结构体，透传所有字段
		var bodyParams larkbitable.SearchAppTableRecordReqBody
		if len(req.Body) > 0 {
			_ = json.Unmarshal(req.Body, &bodyParams)
		}
		larkReq := larkbitable.NewSearchAppTableRecordReqBuilder().
			AppToken(appToken).
			TableId(tableId).
			PageSize(getIntParam(req.Query, "page_size", 20)).
			Body(&bodyParams).
			Build()
		if v := getParam(req.Query, "page_token"); v != "" {
			larkReq = larkbitable.NewSearchAppTableRecordReqBuilder().
				AppToken(appToken).
				TableId(tableId).
				PageSize(getIntParam(req.Query, "page_size", 20)).
				PageToken(v).
				Body(&bodyParams).
				Build()
		}
		resp, err := cloudDocBiz.BaseTablesBusiness.SearchBaseTables(ctx, larkReq)
		if err != nil {
			return nil, err
		}
		return marshalResp(resp.Data)

	case "deleteRecord":
		// 删除单条记录
		appToken := getParam(req.PathParams, "app_token")
		tableId := getParam(req.PathParams, "table_id")
		recordId := getParam(req.PathParams, "record_id")
		if appToken == "" {
			return nil, fmt.Errorf("app_token不能为空")
		}
		if tableId == "" {
			return nil, fmt.Errorf("table_id不能为空")
		}
		if recordId == "" {
			return nil, fmt.Errorf("record_id不能为空")
		}
		larkReq := larkbitable.NewDeleteAppTableRecordReqBuilder().
			AppToken(appToken).
			TableId(tableId).
			RecordId(recordId).
			Build()
		resp, err := cloudDocBiz.BaseTablesBusiness.DeleteAppTableRecord(ctx, larkReq)
		if err != nil {
			return nil, err
		}
		return marshalResp(resp.Data)

	case "batchDeleteRecords":
		// 批量删除记录
		appToken := getParam(req.PathParams, "app_token")
		tableId := getParam(req.PathParams, "table_id")
		if appToken == "" {
			return nil, fmt.Errorf("app_token不能为空")
		}
		if tableId == "" {
			return nil, fmt.Errorf("table_id不能为空")
		}
		var bodyParams struct {
			Records []string `json:"records"`
		}
		if len(req.Body) > 0 {
			if err := json.Unmarshal(req.Body, &bodyParams); err != nil {
				return nil, fmt.Errorf("解析请求体失败: %w", err)
			}
		}
		if len(bodyParams.Records) == 0 {
			return nil, fmt.Errorf("records不能为空")
		}
		larkReq := larkbitable.NewBatchDeleteAppTableRecordReqBuilder().
			AppToken(appToken).
			TableId(tableId).
			Body(&larkbitable.BatchDeleteAppTableRecordReqBody{
				Records: bodyParams.Records,
			}).
			Build()
		resp, err := cloudDocBiz.BaseTablesBusiness.BatchDeleteAppTableRecord(ctx, larkReq)
		if err != nil {
			return nil, err
		}
		return marshalResp(resp.Data)

	case "createRecord":
		// 创建单条记录
		appToken := getParam(req.PathParams, "app_token")
		tableId := getParam(req.PathParams, "table_id")
		if appToken == "" {
			return nil, fmt.Errorf("app_token不能为空")
		}
		if tableId == "" {
			return nil, fmt.Errorf("table_id不能为空")
		}
		var fields map[string]interface{}
		if len(req.Body) > 0 {
			if err := json.Unmarshal(req.Body, &fields); err != nil {
				return nil, fmt.Errorf("解析请求体失败: %w", err)
			}
		}
		larkReq := larkbitable.NewCreateAppTableRecordReqBuilder().
			AppToken(appToken).
			TableId(tableId).
			AppTableRecord(&larkbitable.AppTableRecord{
				Fields: fields,
			}).
			Build()
		resp, err := cloudDocBiz.BaseTablesBusiness.CreateBaseTables(ctx, larkReq)
		if err != nil {
			return nil, err
		}
		return marshalResp(resp.Data)

	case "updateRecord":
		// 更新单条记录
		appToken := getParam(req.PathParams, "app_token")
		tableId := getParam(req.PathParams, "table_id")
		recordId := getParam(req.PathParams, "record_id")
		if appToken == "" {
			return nil, fmt.Errorf("app_token不能为空")
		}
		if tableId == "" {
			return nil, fmt.Errorf("table_id不能为空")
		}
		if recordId == "" {
			return nil, fmt.Errorf("record_id不能为空")
		}
		var fields map[string]interface{}
		if len(req.Body) > 0 {
			if err := json.Unmarshal(req.Body, &fields); err != nil {
				return nil, fmt.Errorf("解析请求体失败: %w", err)
			}
		}
		larkReq := larkbitable.NewUpdateAppTableRecordReqBuilder().
			AppToken(appToken).
			TableId(tableId).
			RecordId(recordId).
			AppTableRecord(&larkbitable.AppTableRecord{
				Fields: fields,
			}).
			Build()
		resp, err := cloudDocBiz.BaseTablesBusiness.UpdateBaseTables(ctx, larkReq)
		if err != nil {
			return nil, err
		}
		return marshalResp(resp.Data)

	default:
		return nil, fmt.Errorf("不支持的操作: %s", req.Action)
	}
}

// 通用响应序列化
// 将飞书SDK响应的Data字段序列化为json.RawMessage透传给前端
func marshalResp(data interface{}) (*feishuCs.BitableProxyResponse, error) {
	raw, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("序列化响应失败: %w", err)
	}
	return (*feishuCs.BitableProxyResponse)(&raw), nil
}

// 从map中获取字符串值
func getParam(m map[string]string, key string) string {
	if m == nil {
		return ""
	}
	return m[key]
}

// 从map中获取整数值
func getIntParam(m map[string]string, key string, defaultVal int) int {
	v := getParam(m, key)
	if v == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return defaultVal
	}
	return n
}
