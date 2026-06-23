package feishu

import (
	feishuBiz "github.com/armylong/armylong-go/internal/business/feishu"
	cloudfileBiz "github.com/armylong/armylong-go/internal/business/feishu/cloud_file"
	feishuCs "github.com/armylong/armylong-go/internal/cs/feishu"
	"github.com/armylong/armylong-go/internal/middlewares"
	"github.com/gin-gonic/gin"
)

// FeishuController 飞书通用API代理
// 前端传api_path+http_method+参数，后端纯HTTP透传到飞书开放平台
type FeishuController struct{}

// 通用代理入口
// 前端传api_path、http_method、query、body等参数，后端直接发起HTTP请求透传
// 用ctx.Data直接写原始JSON字节，ctx.Abort()阻止框架再包装一层
func (c *FeishuController) ActionFeishuProxy(ctx *gin.Context, req *feishuCs.FeishuProxyRequest) {

	if req.ApiPath == "" {
		ctx.JSON(500, gin.H{"code": -1, "msg": "api_path不能为空"})
		ctx.Abort()
		return
	}
	feishuResp, err := feishuBiz.FeishuProxyBusiness.ProxyFeishu(ctx, middlewares.GetLoginUID(ctx), req)
	if err != nil {
		ctx.JSON(500, gin.H{"code": -1, "msg": err.Error()})
		ctx.Abort()
		return
	}
	ctx.Data(200, "application/json; charset=utf-8", *feishuResp)
	ctx.Abort()
}

func (c *FeishuController) ActionUpload(ctx *gin.Context, req *feishuCs.FeishuUploadRequest) (*feishuCs.FeishuUploadResponse, error) {
	fileHeader, err := ctx.FormFile("file")
	if err != nil {
		return nil, err
	}

	file, err := fileHeader.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	uploadReq := &cloudfileBiz.Drive2UploadRequest{
		Type:       cloudfileBiz.Drive2UploadType(req.Type),
		TableToken: req.TableToken,
		ParentType: req.ParentType,
		FileName:   fileHeader.Filename,
		Size:       fileHeader.Size,
		File:       file,
		UploadID:   req.UploadID,
		Seq:        req.Seq,
		BlockNum:   req.BlockNum,
	}

	uploadResp, err := cloudfileBiz.Drive2Business.Upload(ctx.Request.Context(), middlewares.GetLoginUID(ctx), uploadReq)
	if err != nil {
		return nil, err
	}

	return &feishuCs.FeishuUploadResponse{
		Done:      uploadResp.Done,
		FileToken: uploadResp.FileToken,
		Seq:       uploadResp.Seq,
		BlockNum:  uploadResp.BlockNum,
	}, nil
}
