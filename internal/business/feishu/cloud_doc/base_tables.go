package cloud_doc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"

	"github.com/armylong/armylong-go/internal/common/config"
	cloudDocCs "github.com/armylong/armylong-go/internal/cs/feishu/cloud_doc"
	libraryConf "github.com/armylong/go-library/service/conf"
	feishuLibrary "github.com/armylong/go-library/service/feishu"
	libraryFeishu "github.com/armylong/go-library/service/feishu"
	"github.com/armylong/go-library/service/httpx"
	lark "github.com/larksuite/oapi-sdk-go/v3"
	larkcore "github.com/larksuite/oapi-sdk-go/v3/core"
	larkbitable "github.com/larksuite/oapi-sdk-go/v3/service/bitable/v1"
	"github.com/spf13/cast"
)

type baseTablesBusiness struct{}

var BaseTablesBusiness = &baseTablesBusiness{}

// go get -u github.com/larksuite/oapi-sdk-go/v3@latest
// SDK 使用文档：https://open.feishu.cn/document/uAjLw4CM/ukTMukTMukTM/server-side-sdk/golang-sdk-guide/preparations
// 复制该 Demo 后, 需要将 "YOUR_APP_ID", "YOUR_APP_SECRET" 替换为自己应用的 APP_ID, APP_SECRET.
// 以下示例代码默认根据文档示例值填充，如果存在代码问题，请在 API 调试台填上相关必要参数后再复制代码使用
func (b *baseTablesBusiness) SearchBaseTables(ctx context.Context, req *larkbitable.SearchAppTableRecordReq) (res *larkbitable.SearchAppTableRecordResp, err error) {
	fsConfig := libraryConf.GetFsConfig()
	userAccessToken := libraryFeishu.GetUserAccessToken(nil)
	// fmt.Println("userAccessToken:", userAccessToken)

	// 创建 Client
	client := lark.NewClient(fsConfig.AppId, fsConfig.AppSecret)

	// 发起请求
	resp, err := client.Bitable.V1.AppTableRecord.Search(ctx, req, larkcore.WithUserAccessToken(userAccessToken))

	// 处理错误
	if err != nil {
		fmt.Println(err)
		return
	}

	// 服务端错误处理
	if !resp.Success() {
		fmt.Printf("logId: %s, error response: \n%s", resp.RequestId(), larkcore.Prettify(resp.CodeError))
		return nil, resp.CodeError
	}

	// 业务处理
	// fmt.Println(larkcore.Prettify(resp))
	return resp, nil
}

func (b *baseTablesBusiness) UpdateBaseTables(ctx context.Context, req *cloudDocCs.UpdateBaseTablesRequest) (*cloudDocCs.UpdateBaseTablesUrlResponse, error) {
	if req == nil || req.AppToken == "" || req.TableID == "" || req.RecordID == "" {
		return nil, fmt.Errorf("req is nil or app_token or table_id or record_id is empty")
	}
	headerAuthorization := feishuLibrary.GetUserAccessTokenHeader(nil)
	apiUrl := fmt.Sprintf(config.FeishuApiDocBaseTablesUpdateUrl, req.AppToken, req.TableID, req.RecordID)
	// 拼接get参数
	if req.UpdateBaseTablesUrlRequestParams != nil {
		params := url.Values{}
		if req.UpdateBaseTablesUrlRequestParams.UserIDType != "" {
			params.Add("user_id_type", req.UpdateBaseTablesUrlRequestParams.UserIDType)
		}
		if req.UpdateBaseTablesUrlRequestParams.IgnoreConsistencyCheck {
			params.Add("ignore_consistency_check", cast.ToString(req.UpdateBaseTablesUrlRequestParams.IgnoreConsistencyCheck))
		}
		if len(params) > 0 {
			apiUrl += "?" + params.Encode()
		}
	}

	postReq := req.UpdateBaseTablesUrlRequestJson
	postReqByte, _ := json.Marshal(postReq)
	urlResponseByte, err := httpx.PutWithHeader(apiUrl, postReqByte, map[string]string{
		`Authorization`: headerAuthorization,
		`Content-Type`:  `application/json`,
	})
	fmt.Println(apiUrl)
	fmt.Println(string(urlResponseByte))
	if err != nil {
		return nil, errors.New(`请求异常`)
	}

	// 处理响应
	urlResponse := &cloudDocCs.UpdateBaseTablesUrlResponse{}
	err = json.Unmarshal(urlResponseByte, &urlResponse)
	if err != nil {
		return nil, err
	}
	if urlResponse.Code != 0 {
		return nil, fmt.Errorf("code is not 0, msg is %s", urlResponse.Msg)
	}

	return urlResponse, err
}
