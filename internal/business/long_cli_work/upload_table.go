package longcliwork

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
)

const (
	RemoteTypeText         = "Text"         // 文本
	RemoteTypeNumber       = "Number"       // 数字
	RemoteTypeSingleSelect = "SingleSelect" // 单选
	RemoteTypeMultiSelect  = "MultiSelect"  // 多选
	RemoteTypeDateTime     = "DateTime"     // 时间日期
	RemoteTypeAttachment   = "Attachment"   // 附件
	RemoteTypeUser         = "User"         // 用户
	RemoteTypeCheckbox     = "Checkbox"     // 复选框
	RemoteTypePhone        = "Phone"        // 手机号
	RemoteTypeEmail        = "Email"        // 邮箱
	RemoteTypeUrl          = "Url"          // 超链接
	RemoteTypeSingleLink   = "SingleLink"   // 父记录
)

type uploadRemoteItem struct {
	Type  string `json:"type"`
	Key   string `json:"key"`
	Value any    `json:"value"`
}

func UploadTable(ctx context.Context, task *longWorkModel.TbLongWorkTask, uploadRemotes []map[*longWorkModel.TaskDataItem][]uploadRemoteItem) error {
	// 分成新增和更新两组，同时保留指针对应关系
	var createRecords []map[string]interface{}
	var updateRecords []map[string]interface{}
	var createPtrs []*longWorkModel.TaskDataItem // 新增对应的指针，按顺序，用于回写record_id

	for _, remoteMap := range uploadRemotes {
		for taskDataItem, types := range remoteMap {
			// 根据类型构造 fields
			fields := make(map[string]interface{})
			for _, r := range types {
				switch r.Type {
				case RemoteTypeAttachment:
					// 附件类型：file_token 数组
					if tokens, ok := r.Value.([]string); ok {
						arr := make([]map[string]string, 0, len(tokens))
						for _, t := range tokens {
							arr = append(arr, map[string]string{"file_token": t})
						}
						fields[r.Key] = arr
					}
				default:
					fields[r.Key] = r.Value
				}
			}

			if taskDataItem.RecordId == "" {
				createRecords = append(createRecords, map[string]interface{}{"fields": fields})
				createPtrs = append(createPtrs, taskDataItem)
			} else {
				updateRecords = append(updateRecords, map[string]interface{}{
					"record_id": taskDataItem.RecordId,
					"fields":    fields,
				})
			}
		}
	}

	// 批量新增
	if len(createRecords) > 0 {
		reqBody, _ := json.Marshal(map[string]interface{}{"records": createRecords})
		respData, err := callTableProxy("/open-apis/bitable/v1/apps/"+task.RemoteTable.Token+"/tables/"+task.RemoteTable.TableId+"/records/batch_create", reqBody)
		if err != nil {
			return fmt.Errorf("批量新增失败: %w", err)
		}

		// 解析飞书响应，按顺序回写 record_id
		var resp struct {
			Records []struct {
				RecordId string `json:"record_id"`
			} `json:"records"`
		}
		if err := json.Unmarshal(respData.Data, &resp); err != nil {
			return fmt.Errorf("解析新增响应失败: %w", err)
		}
		// 按顺序回写
		for i, record := range resp.Records {
			if i < len(createPtrs) {
				createPtrs[i].RecordId = record.RecordId
			}
		}
	}

	// 批量更新
	if len(updateRecords) > 0 {
		reqBody, _ := json.Marshal(map[string]interface{}{"records": updateRecords})
		_, err := callTableProxy("/open-apis/bitable/v1/apps/"+task.RemoteTable.Token+"/tables/"+task.RemoteTable.TableId+"/records/batch_update", reqBody)
		if err != nil {
			return fmt.Errorf("批量更新失败: %w", err)
		}
	}

	return nil
}

// callTableProxy 通过服务器的 tableProxy 接口透传调用飞书API
// 参考doPrepareRequest的写法，直接发HTTP请求，不走RequestAPI（tableProxy返回飞书原始响应，格式不匹配）
func callTableProxy(apiPath string, body []byte) (*tableProxyResponse, error) {
	if CliConfig.Token == "" {
		return nil, fmt.Errorf("读取 token 失败")
	}
	if CliConfig.Server == "" {
		return nil, fmt.Errorf("服务器地址为空")
	}

	type proxyRequest struct {
		ApiPath    string          `json:"api_path"`
		HttpMethod string          `json:"http_method"`
		Body       json.RawMessage `json:"body"`
	}

	reqBody, _ := json.Marshal(proxyRequest{
		ApiPath:    apiPath,
		HttpMethod: http.MethodPost,
		Body:       body,
	})

	url := fmt.Sprintf("http://%s/remote_table/tableProxy", CliConfig.Server)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(reqBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", CliConfig.Token)

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBody))
	}

	// tableProxy 直接返回飞书原始响应，解析 code/msg/data
	var proxyResp tableProxyResponse
	if err := json.Unmarshal(respBody, &proxyResp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if proxyResp.Code != 0 {
		fmt.Println(proxyResp)
		if proxyResp.Code == 1254043 {
			return nil, fmt.Errorf("远程表格接口错误: record_id不存在")
		}

		return nil, fmt.Errorf("远程表格接口错误: %s", proxyResp.Msg)
	}

	return &proxyResp, nil
}
