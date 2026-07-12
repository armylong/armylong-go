package config

import "fmt"

// 飞书开放平台基础URL
const FeishuBaseUrl = "https://open.feishu.cn"

// 飞书API地址
const (
	// 多维表格记录搜索
	feishuApiTablesSearchUrl = "/open-apis/bitable/v1/apps/%s/tables/%s/records/search"

	// 多维表格记录更新
	feishuApiTablesUpdateUrl = "/open-apis/bitable/v1/apps/%s/tables/%s/records/%s"

	// 上传文件 - 预上传
	feishuApiUploadPrepareUrl = "/open-apis/drive/v1/medias/upload_prepare"

	// 上传文件 - 完成上传
	feishuApiUploadFinishUrl = "/open-apis/drive/v1/medias/upload_finish"
)

func FeishuApiTablesSearchUrl(appId, tableToken string) string {
	return fmt.Sprintf(feishuApiTablesSearchUrl, appId, tableToken)
}

func FeishuApiTablesUpdateUrl(appId, tableToken, recordId string) string {
	return fmt.Sprintf(feishuApiTablesUpdateUrl, appId, tableToken, recordId)
}

func FeishuApiUploadPrepareUrl() string {
	return fmt.Sprintf(feishuApiUploadPrepareUrl)
}

func FeishuApiUploadFinishUrl() string {
	return fmt.Sprintf(feishuApiUploadFinishUrl)
}
