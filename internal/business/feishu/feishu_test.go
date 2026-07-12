package feishu

import (
	"context"
	"fmt"
	"sync"
	"testing"

	feishuLibrary "github.com/armylong/go-library/service/feishu"
)

var ctx = context.Background()

func TestInitUserAccessToken(t *testing.T) {
	code := "3Bypw9B8f9w5AcIdF8a18B2GJaEGJefA"
	userAccessTokenHeader := feishuLibrary.GetUserAccessTokenHeader(&feishuLibrary.GetUserAccessTokenRequest{
		Code:        code,
		RedirectURI: `http://localhost/static/feishu-bitable/callback`,
	})
	fmt.Println(userAccessTokenHeader)
}

func TestRefreshUserAccessToken(t *testing.T) {
	feishuLibrary.GetUserAccessTokenHeader(nil)
	// feishuLibrary.GetUserAccessTokenHeader(nil)
	// userAccessTokenHeader := feishuLibrary.GetUserAccessTokenHeader(nil)
	// fmt.Println(userAccessTokenHeader)
}

func TestGetUserAccessToken(t *testing.T) {
	// 并发获取用户AccessTokenHeader
	wg := sync.WaitGroup{}
	wg.Add(5)
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			feishuLibrary.GetUserAccessTokenHeader(nil)
		}()
	}
	wg.Wait()
}

func TestUploadFile(t *testing.T) {
	// 上传文件
	// filePath := "/Users/zhangzelong/works/19m.file"
	filePath := "/Users/zhangzelong/works/23m.file"
	fileToken, err := Drive2Business.UploadByPath(ctx, 1, filePath, "IaBvbWMNbaUHqrsI0lucHQ4XnGn")
	if err != nil {
		t.Errorf("上传文件失败: %v", err)
	}
	fmt.Println(fileToken)
}
