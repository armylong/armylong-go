package cloudfile

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	libraryFeishu "github.com/armylong/go-library/service/feishu"
	lark "github.com/larksuite/oapi-sdk-go/v3"
	larkcore "github.com/larksuite/oapi-sdk-go/v3/core"
	larkdrive "github.com/larksuite/oapi-sdk-go/v3/service/drive/v1"
)

type driveBusiness struct{}

var DriveBusiness = &driveBusiness{}

func (b *driveBusiness) UploadAll(ctx context.Context, filePath string, tableToken string) (fileToken string, err error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("打开文件失败: %w", err)
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		return "", fmt.Errorf("获取文件信息失败: %w", err)
	}

	fsConfig := libraryFeishu.GetFsConfig()
	userAccessToken := libraryFeishu.GetUserAccessToken(nil)

	client := lark.NewClient(fsConfig.AppId, fsConfig.AppSecret)

	req := larkdrive.NewUploadAllMediaReqBuilder().
		Body(larkdrive.NewUploadAllMediaReqBodyBuilder().
			FileName(filepath.Base(filePath)).
			ParentType(`bitable_file`).
			ParentNode(tableToken).
			Size(int(stat.Size())).
			Extra(fmt.Sprintf(`{\"drive_route_token\":\"%s\"}`, tableToken)).
			File(f).
			Build()).
		Build()

	// 发起请求
	resp, err := client.Drive.V1.Media.UploadAll(ctx, req, larkcore.WithUserAccessToken(userAccessToken))

	// 处理错误
	if err != nil {
		return "", fmt.Errorf("上传文件失败: %w", err)
	}

	// 服务端错误处理
	if !resp.Success() {
		fmt.Printf("logId: %s, error response: \n%s", resp.RequestId(), larkcore.Prettify(resp.CodeError))
		return "", resp.CodeError
	}

	// 业务处理
	// fmt.Println(larkcore.Prettify(resp))

	return *resp.Data.FileToken, nil
}
