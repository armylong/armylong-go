package ppz

import (
	ppzModel "github.com/armylong/armylong-go/internal/model/ppz"
)

type BusinessAreaListRequest struct {
	Page     int    `json:"page" form:"page"`
	PageSize int    `json:"page_size" form:"page_size"`
	Status   int    `json:"status" form:"status"`
	Keyword  string `json:"keyword" form:"keyword"`
}

type BusinessAreaItem struct {
	AreaId    int64                `json:"area_id"`
	AreaName  string               `json:"area_name"`
	AreaFence *ppzModel.AreaFence  `json:"area_fence"`
	Status    int                  `json:"status"`
	CreatedAt string               `json:"created_at"`
	UpdatedAt string               `json:"updated_at"`
}

type BusinessAreaListResponse struct {
	List     []*BusinessAreaItem `json:"list"`
	Total    int64               `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"page_size"`
}

type BusinessAreaCreateRequest struct {
	AreaName  string              `json:"area_name" form:"area_name"`
	AreaFence *ppzModel.AreaFence `json:"area_fence" form:"area_fence"`
}

type BusinessAreaCreateResponse struct {
	AreaId int64 `json:"area_id"`
}

type BusinessAreaUpdateRequest struct {
	AreaId    int64               `json:"area_id" form:"area_id"`
	AreaName  string              `json:"area_name" form:"area_name"`
	AreaFence *ppzModel.AreaFence `json:"area_fence" form:"area_fence"`
}

type BusinessAreaUpdateResponse struct{}

type BusinessAreaGetRequest struct {
	AreaId int64 `json:"area_id" form:"area_id"`
}

type BusinessAreaGetResponse struct {
	Area *BusinessAreaItem `json:"area"`
}

type BusinessAreaDisableRequest struct {
	AreaId int64 `json:"area_id" form:"area_id"`
}

type BusinessAreaDisableResponse struct{}

type BusinessAreaEnableRequest struct {
	AreaId int64 `json:"area_id" form:"area_id"`
}

type BusinessAreaEnableResponse struct{}

type BusinessAreaDeleteRequest struct {
	AreaId int64 `json:"area_id" form:"area_id"`
}

type BusinessAreaDeleteResponse struct{}
