package feishu

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	feishuConfig "github.com/armylong/armylong-go/internal/common/config/feishu"
	feishuCs "github.com/armylong/armylong-go/internal/cs/feishu"
	libraryFeishu "github.com/armylong/go-library/service/feishu"
	lark "github.com/larksuite/oapi-sdk-go/v3"
	larkcore "github.com/larksuite/oapi-sdk-go/v3/core"
	larkdrive "github.com/larksuite/oapi-sdk-go/v3/service/drive/v1"
)

type DriveUploadType string

const uploadAllMaxSize = 20 * 1024 * 1024

const (
	Drive2UploadTypeAll       DriveUploadType = "UploadAll"
	Drive2UploadTypeMultipart DriveUploadType = "UploadMultipart"
)

type DriveUploadRequest struct {
	Type       DriveUploadType
	TableToken string
	ParentType string
	FileName   string
	Size       int64
	File       io.Reader
	UploadID   string
	Seq        int
	BlockNum   int
}

type DriveUploadResponse struct {
	Done      bool
	FileToken string
	Seq       int
	BlockNum  int
}

type driveBusiness struct{}

var DriveBusiness = &driveBusiness{}

// Upload 上传文件统一入口 目前只有上传接口和此文件内的UploadByPath两次调用
// userAccessToken非必填，若为空则从数据库中获取用户token
func (b *driveBusiness) Upload(ctx context.Context, uid int64, userAccessToken string, req *DriveUploadRequest) (*DriveUploadResponse, error) {
	if req == nil {
		return nil, fmt.Errorf("上传参数不能为空")
	}

	if userAccessToken == "" {
		userAccessToken = libraryFeishu.GetUserAccessToken(&libraryFeishu.GetUserAccessTokenRequest{UID: uid})
	}

	switch req.Type {
	case Drive2UploadTypeAll:
		return b.uploadAll(ctx, uid, userAccessToken, req)
	case Drive2UploadTypeMultipart:
		return b.uploadMultipart(ctx, uid, userAccessToken, req)
	default:
		return nil, fmt.Errorf("不支持的上传类型: %s", req.Type)
	}
}

func (b *driveBusiness) uploadAll(ctx context.Context, uid int64, userAccessToken string, req *DriveUploadRequest) (*DriveUploadResponse, error) {
	if err := validateDrive2UploadAllRequest(req); err != nil {
		return nil, err
	}
	if req.Size > uploadAllMaxSize {
		return nil, fmt.Errorf("文件大小超过20MB，请改用分片上传")
	}

	if userAccessToken == "" {
		userAccessToken = libraryFeishu.GetUserAccessToken(&libraryFeishu.GetUserAccessTokenRequest{UID: uid})
	}
	if userAccessToken == "" {
		return nil, fmt.Errorf("获取远程token失败")
	}

	parentType := strings.TrimSpace(req.ParentType)
	if parentType == "" {
		parentType = `bitable_file`
	}

	client := newDrive2Client(uid)
	uploadReq := larkdrive.NewUploadAllMediaReqBuilder().
		Body(larkdrive.NewUploadAllMediaReqBodyBuilder().
			FileName(req.FileName).
			ParentType(parentType).
			ParentNode(req.TableToken).
			Size(int(req.Size)).
			Extra(fmt.Sprintf(`{\"drive_route_token\":\"%s\"}`, req.TableToken)).
			File(req.File).
			Build()).
		Build()

	resp, err := client.Drive.V1.Media.UploadAll(ctx, uploadReq, larkcore.WithUserAccessToken(userAccessToken))
	if err != nil {
		return nil, fmt.Errorf("上传文件失败: %w", err)
	}
	if !resp.Success() {
		return nil, resp.CodeError
	}
	if resp.Data == nil || resp.Data.FileToken == nil {
		return nil, fmt.Errorf("上传文件失败: 缺少 file_token")
	}

	return &DriveUploadResponse{
		Done:      true,
		FileToken: *resp.Data.FileToken,
	}, nil
}

func (b *driveBusiness) uploadMultipart(ctx context.Context, uid int64, userAccessToken string, req *DriveUploadRequest) (*DriveUploadResponse, error) {
	if err := validateDrive2UploadMultipartRequest(req); err != nil {
		return nil, err
	}

	if userAccessToken == "" {
		userAccessToken = libraryFeishu.GetUserAccessToken(&libraryFeishu.GetUserAccessTokenRequest{UID: uid})
	}
	if userAccessToken == "" {
		return nil, fmt.Errorf("获取远程token失败")
	}

	client := newDrive2Client(uid)
	partReq := larkdrive.NewUploadPartMediaReqBuilder().
		Body(larkdrive.NewUploadPartMediaReqBodyBuilder().
			UploadId(req.UploadID).
			Seq(req.Seq).
			Size(int(req.Size)).
			File(req.File).
			Build()).
		Build()

	partResp, err := client.Drive.V1.Media.UploadPart(ctx, partReq, larkcore.WithUserAccessToken(userAccessToken))
	if err != nil {
		return nil, fmt.Errorf("上传分片%d失败: %w", req.Seq, err)
	}
	if !partResp.Success() {
		return nil, fmt.Errorf("上传分片%d失败: %s", req.Seq, larkcore.Prettify(partResp.CodeError))
	}

	result := &DriveUploadResponse{
		Done:     false,
		Seq:      req.Seq,
		BlockNum: req.BlockNum,
	}
	if req.Seq != req.BlockNum-1 {
		return result, nil
	}

	finishBody, _ := json.Marshal(map[string]any{
		"upload_id": req.UploadID,
		"block_num": req.BlockNum,
	})
	finishReq := &feishuCs.FeishuProxyRequest{
		ApiPath:    feishuConfig.FeishuApiUploadFinishUrl(),
		HttpMethod: http.MethodPost,
		Body:       finishBody,
	}
	finishRespJson, err := FeishuProxyBusiness.ProxyFeishu(ctx, uid, finishReq)
	if err != nil {
		return nil, fmt.Errorf("完成上传失败: %w", err)
	}
	var finishResp larkdrive.UploadFinishMediaResp
	if _err := json.Unmarshal(*finishRespJson, &finishResp); _err != nil {
		return nil, fmt.Errorf("解析飞书响应失败: %v", _err)
	}

	if !finishResp.Success() {
		return nil, fmt.Errorf("完成上传失败: %s", larkcore.Prettify(finishResp.CodeError))
	}
	if finishResp.Data == nil || finishResp.Data.FileToken == nil {
		return nil, fmt.Errorf("完成上传失败: 缺少 file_token")
	}

	result.Done = true
	result.FileToken = *finishResp.Data.FileToken
	return result, nil
}

func validateDrive2UploadAllRequest(req *DriveUploadRequest) error {
	if req == nil {
		return fmt.Errorf("上传参数不能为空")
	}
	if strings.TrimSpace(req.TableToken) == "" {
		return fmt.Errorf("tableToken不能为空")
	}
	if strings.TrimSpace(req.FileName) == "" {
		return fmt.Errorf("fileName不能为空")
	}
	if req.Size <= 0 {
		return fmt.Errorf("文件大小必须大于0")
	}
	if req.File == nil {
		return fmt.Errorf("文件内容不能为空")
	}
	return nil
}

func validateDrive2UploadMultipartRequest(req *DriveUploadRequest) error {
	if req == nil {
		return fmt.Errorf("上传参数不能为空")
	}
	if strings.TrimSpace(req.UploadID) == "" {
		return fmt.Errorf("uploadId不能为空")
	}
	if req.BlockNum <= 0 {
		return fmt.Errorf("blockNum必须大于0")
	}
	if req.Seq < 0 || req.Seq >= req.BlockNum {
		return fmt.Errorf("seq超出范围")
	}
	if req.Size <= 0 {
		return fmt.Errorf("分片大小必须大于0")
	}
	if req.File == nil {
		return fmt.Errorf("分片内容不能为空")
	}
	return nil
}

func newDrive2Client(uid int64) *lark.Client {
	fsConfig := libraryFeishu.GetFsConfigByUid(uid)
	client := lark.NewClient(fsConfig.AppId, fsConfig.AppSecret)
	return client
}

// 上传文件 根据路径上传文件
func (b *driveBusiness) UploadByPath(ctx context.Context, uid int64, filePath string, tableToken string) (fileToken string, err error) {
	// 打开文件
	f, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("打开文件失败: %w", err)
	}
	defer f.Close()

	// 获取文件信息
	stat, err := f.Stat()
	if err != nil {
		return "", fmt.Errorf("获取文件信息失败: %w", err)
	}
	fileSize := stat.Size()
	fileName := filepath.Base(filePath)

	userAccessToken := libraryFeishu.GetUserAccessToken(&libraryFeishu.GetUserAccessTokenRequest{UID: uid})

	// 小于等于20MB走单次上传
	if fileSize <= uploadAllMaxSize {
		fmt.Printf("%s 上传文件...", fileName)
		resp, err := b.Upload(ctx, uid, userAccessToken, &DriveUploadRequest{
			Type:       Drive2UploadTypeAll,
			TableToken: tableToken,
			FileName:   fileName,
			Size:       fileSize,
			File:       f,
		})
		if err != nil {
			return "", err
		}
		fmt.Printf(" 完成 %s\n", resp.FileToken)
		return resp.FileToken, nil
	}

	// 大于20MB走分片上传
	// 1. 预上传：通过 ProxyFeishu 透传飞书 upload_prepare 接口
	prepareBody, _ := json.Marshal(map[string]any{
		"file_name":   fileName,
		"parent_type": "bitable_file",
		"parent_node": tableToken,
		"size":        fileSize,
		"extra":       fmt.Sprintf(`{"drive_route_token":"%s"}`, tableToken),
	})
	prepareReq := &feishuCs.FeishuProxyRequest{
		ApiPath:    feishuConfig.FeishuApiUploadPrepareUrl(),
		HttpMethod: http.MethodPost,
		Body:       prepareBody,
	}
	prepareResp, err := FeishuProxyBusiness.ProxyFeishu(ctx, uid, prepareReq)
	if err != nil {
		return "", fmt.Errorf("预上传失败: %w", err)
	}

	// 解析预上传响应
	var prepareResult struct {
		Code int `json:"code"`
		Data struct {
			UploadID  string `json:"upload_id"`
			BlockSize int    `json:"block_size"`
			BlockNum  int    `json:"block_num"`
		} `json:"data"`
		Msg string `json:"msg"`
	}
	if err := json.Unmarshal(*prepareResp, &prepareResult); err != nil {
		return "", fmt.Errorf("解析预上传响应失败: %w", err)
	}
	if prepareResult.Code != 0 {
		return "", fmt.Errorf("预上传失败: %s", prepareResult.Msg)
	}

	uploadID := prepareResult.Data.UploadID
	blockSize := int64(prepareResult.Data.BlockSize)
	blockNum := prepareResult.Data.BlockNum

	// 2. 逐片上传
	for seq := 0; seq < blockNum; seq++ {
		fmt.Printf("\r%s 上传分片 %d/%d...", fileName, seq+1, blockNum)
		offset := int64(seq) * blockSize
		chunkSize := blockSize
		if fileSize-offset < chunkSize {
			chunkSize = fileSize - offset
		}

		// 读取分片
		chunk := make([]byte, chunkSize)
		if _, err := f.ReadAt(chunk, offset); err != nil && err != io.EOF {
			return "", fmt.Errorf("读取分片%d失败: %w", seq, err)
		}

		resp, err := b.Upload(ctx, uid, userAccessToken, &DriveUploadRequest{
			Type:       Drive2UploadTypeMultipart,
			TableToken: tableToken,
			UploadID:   uploadID,
			Seq:        seq,
			BlockNum:   blockNum,
			Size:       chunkSize,
			File:       bytes.NewReader(chunk),
		})
		if err != nil {
			return "", fmt.Errorf("上传分片%d失败: %w", seq, err)
		}

		// 最后一片返回 file_token
		if resp.Done {
			fmt.Printf(" 完成 %s\n", resp.FileToken)
			return resp.FileToken, nil
		}
	}

	return "", fmt.Errorf("分片上传完成但未收到 file_token")
}
