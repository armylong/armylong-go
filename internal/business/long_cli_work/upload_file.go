package longcliwork

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"

	"github.com/armylong/armylong-go/internal/common/config"
	longcliConfig "github.com/armylong/armylong-go/internal/common/config/long_cli"
)

// uploadAllMaxSize 单次上传上限 20MB（与飞书限制一致）
const uploadAllMaxSize = 20 * 1024 * 1024

// UploadFile 上传文件到飞书（通过服务器中转，token 不暴露给端上）
// filePath: 本地文件路径
// tableToken: 飞书表格 token（公开信息）
// 返回飞书 file_token
func UploadFile(ctx context.Context, filePath, tableToken string) (string, error) {
	stat, err := os.Stat(filePath)
	if err != nil {
		return "", fmt.Errorf("获取文件信息失败: %w", err)
	}

	if stat.Size() <= uploadAllMaxSize {
		return uploadAll(filePath, tableToken, stat.Size())
	}
	return uploadMultipart(filePath, tableToken, stat.Size())
}

// uploadAll 单次上传（文件 <= 20MB）
func uploadAll(filePath, tableToken string, fileSize int64) (string, error) {
	// 构造 multipart/form-data 请求
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	// 表单字段
	_ = writer.WriteField("type", "UploadAll")
	_ = writer.WriteField("table_token", tableToken)

	// 文件
	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

	part, err := writer.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(part, file); err != nil {
		return "", fmt.Errorf("写入文件内容失败: %w", err)
	}
	writer.Close()

	// 发送请求
	respData, err := doUploadRequest(writer.FormDataContentType(), &body)
	if err != nil {
		return "", err
	}

	if !respData.Data.Done {
		return "", fmt.Errorf("上传未完成")
	}
	return respData.Data.FileToken, nil
}

// uploadMultipart 分片上传（文件 > 20MB）
func uploadMultipart(filePath, tableToken string, fileSize int64) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

	// 1. 预上传：拿 upload_id + block_size + block_num
	prepareResp, err := doPrepareRequest(filepath.Base(filePath), tableToken, fileSize)
	if err != nil {
		return "", fmt.Errorf("预上传失败: %w", err)
	}

	uploadID := prepareResp.UploadID
	blockSize := int64(prepareResp.BlockSize)
	blockNum := prepareResp.BlockNum

	// 2. 逐片上传
	for seq := 0; seq < blockNum; seq++ {
		fmt.Printf("\r%s 上传分片 %d/%d...", filepath.Base(filePath), seq+1, blockNum)
		offset := int64(seq) * blockSize
		chunkSize := blockSize
		if fileSize-offset < chunkSize {
			chunkSize = fileSize - offset
		}

		// 读取分片
		chunk := make([]byte, chunkSize)
		if _, err := file.ReadAt(chunk, offset); err != nil && err != io.EOF {
			return "", fmt.Errorf("读取分片%d失败: %w", seq, err)
		}

		// 构造 multipart 请求
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		_ = writer.WriteField("type", "UploadMultipart")
		_ = writer.WriteField("table_token", tableToken)
		_ = writer.WriteField("upload_id", uploadID)
		_ = writer.WriteField("seq", fmt.Sprintf("%d", seq))
		_ = writer.WriteField("block_num", fmt.Sprintf("%d", blockNum))

		part, err := writer.CreateFormFile("file", filepath.Base(filePath))
		if err != nil {
			return "", err
		}
		if _, err := part.Write(chunk); err != nil {
			return "", err
		}
		writer.Close()

		// 发送请求
		respData, err := doUploadRequest(writer.FormDataContentType(), &body)
		if err != nil {
			return "", fmt.Errorf("上传分片%d失败: %w", seq, err)
		}

		// 最后一片返回 file_token
		if respData.Data.Done {
			fmt.Printf(" 完成\n")
			return respData.Data.FileToken, nil
		}
	}

	return "", fmt.Errorf("分片上传完成但未收到 file_token")
}

// uploadResponse 上传接口响应（外层包装）
type uploadResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		Done      bool   `json:"done"`
		FileToken string `json:"file_token"`
		Seq       int    `json:"seq"`
		BlockNum  int    `json:"block_num"`
	} `json:"data"`
}

// doUploadRequest 发送上传请求，携带 agent token 认证
func doUploadRequest(contentType string, body io.Reader) (*uploadResponse, error) {
	// 读取本地 agent token（用户 JWT token）
	token, err := os.ReadFile(longcliConfig.TokenPath)
	if err != nil {
		return nil, fmt.Errorf("读取 token 失败: %w", err)
	}

	// 上传接口地址
	url := fmt.Sprintf("http://%s/remote_table/upload", config.CdnHost)

	req, err := http.NewRequest("POST", url, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Authorization", string(token))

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

	var result uploadResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	return &result, nil
}

// ##################################### 下面是预上传接口逻辑 #####################################

// prepareResponse 预上传响应
type prepareResponse struct {
	UploadID  string `json:"upload_id"`
	BlockSize int    `json:"block_size"`
	BlockNum  int    `json:"block_num"`
}

// tableProxyResponse tableProxy 接口响应（tableProxy 用 ctx.Data 直接返回原始响应，无 longgin 包装）
type tableProxyResponse struct {
	Code int             `json:"code"`
	Data json.RawMessage `json:"data"`
	Msg  string          `json:"msg"`
}

// doPrepareRequest 调用预上传接口，获取 upload_id + block_size + block_num
func doPrepareRequest(fileName, tableToken string, fileSize int64) (*prepareResponse, error) {
	// 读取本地 agent token
	token, err := os.ReadFile(longcliConfig.TokenPath)
	if err != nil {
		return nil, fmt.Errorf("读取 token 失败: %w", err)
	}

	// 预上传请求体
	prepareBody := map[string]any{
		"file_name":   fileName,
		"parent_type": "bitable_file",
		"parent_node": tableToken,
		"size":        fileSize,
		"extra":       fmt.Sprintf(`{"drive_route_token":"%s"}`, tableToken),
	}
	bodyBytes, _ := json.Marshal(prepareBody)

	// tableProxy 请求体（body 用 json.RawMessage 避免 []byte 被 base64 编码）
	type tableProxyRequest struct {
		ApiPath    string          `json:"api_path"`
		HttpMethod string          `json:"http_method"`
		Body       json.RawMessage `json:"body"`
	}
	proxyBytes, _ := json.Marshal(tableProxyRequest{
		ApiPath:    "/open-apis/drive/v1/medias/upload_prepare",
		HttpMethod: "POST",
		Body:       bodyBytes,
	})

	// 发送请求
	url := fmt.Sprintf("http://%s/remote_table/tableProxy", config.CdnHost)
	req, err := http.NewRequest("POST", url, bytes.NewReader(proxyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", string(token))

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

	// tableProxy 直接返回原始响应，只有一层
	var proxyResp tableProxyResponse
	if err := json.Unmarshal(respBody, &proxyResp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if proxyResp.Code != 0 {
		return nil, fmt.Errorf("预上传失败: %s", proxyResp.Msg)
	}

	// 解析 upload_id + block_size + block_num
	var result prepareResponse
	if err := json.Unmarshal(proxyResp.Data, &result); err != nil {
		return nil, fmt.Errorf("解析预上传数据失败: %w", err)
	}

	return &result, nil
}
