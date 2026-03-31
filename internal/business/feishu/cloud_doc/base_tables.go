package cloud_doc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"

	"github.com/armylong/armylong-go/internal/common/config"
	cloudDocCs "github.com/armylong/armylong-go/internal/cs/feishu/cloud_doc"
	feishuLibrary "github.com/armylong/go-library/service/feishu"
	"github.com/armylong/go-library/service/httpx"
	"github.com/spf13/cast"
)

type baseTablesBusiness struct{}

var BaseTablesBusiness = &baseTablesBusiness{}

func (b *baseTablesBusiness) SearchBaseTables(ctx context.Context, req *cloudDocCs.SearchBaseTablesRequest) (*cloudDocCs.SearchBaseTablesUrlResponse, error) {
	if req == nil || req.AppToken == "" || req.TableID == "" {
		return nil, fmt.Errorf("req is nil or app_token or table_id is empty")
	}
	headerAuthorization := feishuLibrary.GetUserAccessTokenHeader(``, ``)
	apiUrl := fmt.Sprintf(config.FeishuApiDocBaseTablesSearchUrl, req.AppToken, req.TableID)
	// 拼接get参数
	if req.SearchBaseTablesUrlRequestParams != nil {
		params := url.Values{}
		if req.SearchBaseTablesUrlRequestParams.UserIDType != "" {
			params.Add("user_id_type", req.SearchBaseTablesUrlRequestParams.UserIDType)
		}
		if req.SearchBaseTablesUrlRequestParams.PageSize > 0 {
			params.Add("page_size", cast.ToString(req.SearchBaseTablesUrlRequestParams.PageSize))
		}
		if req.SearchBaseTablesUrlRequestParams.PageToken != "" {
			params.Add("page_token", req.SearchBaseTablesUrlRequestParams.PageToken)
		}
		if len(params) > 0 {
			apiUrl += "?" + params.Encode()
		}
	}

	postReq := &cloudDocCs.SearchBaseTablesUrlRequestJson{}
	if req.SearchBaseTablesUrlRequestJson != nil {
		postReq = req.SearchBaseTablesUrlRequestJson
	}
	postReqByte, _ := json.Marshal(postReq)
	urlResponseByte, err := httpx.PostWithHeader(apiUrl, postReqByte, map[string]string{
		`Authorization`: headerAuthorization,
		`Content-Type`:  `application/json`,
	})
	// fmt.Println(string(urlResponseByte))
	fmt.Println(apiUrl)
	fmt.Println(string(postReqByte))
	if err != nil {
		return nil, errors.New(`请求异常`)
	}

	// 处理响应
	urlResponse := &cloudDocCs.SearchBaseTablesUrlResponse{}
	err = json.Unmarshal(urlResponseByte, &urlResponse)
	if err != nil {
		return nil, err
	}
	if urlResponse.Code != 0 {
		return nil, fmt.Errorf("code is not 0, msg is %s", urlResponse.Msg)
	}

	return urlResponse, err
}

func (b *baseTablesBusiness) UpdateBaseTables(ctx context.Context, req *cloudDocCs.UpdateBaseTablesRequest) (*cloudDocCs.UpdateBaseTablesUrlResponse, error) {
	if req == nil || req.AppToken == "" || req.TableID == "" || req.RecordID == "" {
		return nil, fmt.Errorf("req is nil or app_token or table_id or record_id is empty")
	}
	headerAuthorization := feishuLibrary.GetUserAccessTokenHeader(``, ``)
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
