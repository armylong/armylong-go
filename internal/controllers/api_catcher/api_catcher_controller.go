package api_catcher

import (
	"errors"

	apiCatcherBusiness "github.com/armylong/armylong-go/internal/business/api_catcher"
	apiCatcherCs "github.com/armylong/armylong-go/internal/cs/api_catcher"
	"github.com/gin-gonic/gin"
)

type ApiCatcherController struct {
}

func (c *ApiCatcherController) ActionUpload(ctx *gin.Context, req *apiCatcherCs.UploadRequest) (*apiCatcherCs.UploadResponse, error) {
	id, err := apiCatcherBusiness.ApiCatcherBusiness.Upload(ctx, req)
	if err != nil {
		return nil, err
	}

	return &apiCatcherCs.UploadResponse{
		Success: true,
		Message: "上传成功",
		ID:      id,
	}, nil
}

func (c *ApiCatcherController) ActionList(ctx *gin.Context, req *apiCatcherCs.BaseRequest) (*apiCatcherCs.ListResponse, error) {
	list, total, err := apiCatcherBusiness.ApiCatcherBusiness.List(ctx, req.Limit, req.Offset)
	if err != nil {
		return nil, err
	}

	return &apiCatcherCs.ListResponse{
		List:  list,
		Total: total,
	}, nil
}

func (c *ApiCatcherController) ActionGet(ctx *gin.Context, req *apiCatcherCs.GetRequest) (*apiCatcherCs.ApiCatcherRecord, error) {
	record, err := apiCatcherBusiness.ApiCatcherBusiness.GetById(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	return record, nil
}

func (c *ApiCatcherController) ActionDelete(ctx *gin.Context, req *apiCatcherCs.DeleteRequest) (*apiCatcherCs.CommonResponse, error) {
	err := apiCatcherBusiness.ApiCatcherBusiness.Delete(ctx, req.ID)
	if err != nil {
		return nil, err
	}

	return &apiCatcherCs.CommonResponse{
		Success: true,
		Message: "删除成功",
	}, nil
}

func (c *ApiCatcherController) ActionDownload(ctx *gin.Context, req *apiCatcherCs.DownloadRequest) (*apiCatcherCs.ListResponse, error) {
	if req.Date == "" {
		return nil, errors.New("date参数不能为空")
	}

	list, err := apiCatcherBusiness.ApiCatcherBusiness.Download(ctx, req.ID, req.Limit, req.Date)
	if err != nil {
		return nil, err
	}

	return &apiCatcherCs.ListResponse{
		List:  list,
		Total: len(list),
	}, nil
}
