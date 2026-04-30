package ppz

type BusinessRouteListRequest struct {
	Page     int    `json:"page" form:"page"`
	PageSize int    `json:"page_size" form:"page_size"`
	Status   int    `json:"status" form:"status"`
	Keyword  string `json:"keyword" form:"keyword"`
}

type BusinessRouteItem struct {
	RouteId    int64  `json:"route_id"`
	RouteName  string `json:"route_name"`
	AAreaId    int64  `json:"a_area_id"`
	AAreaName  string `json:"a_area_name"`
	BAreaId    int64  `json:"b_area_id"`
	BAreaName  string `json:"b_area_name"`
	Status     int    `json:"status"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

type BusinessRouteListResponse struct {
	List     []*BusinessRouteItem `json:"list"`
	Total    int64                `json:"total"`
	Page     int                  `json:"page"`
	PageSize int                  `json:"page_size"`
}

type BusinessRouteCreateRequest struct {
	RouteName string `json:"route_name" form:"route_name"`
	AAreaId   int64  `json:"a_area_id" form:"a_area_id"`
	BAreaId   int64  `json:"b_area_id" form:"b_area_id"`
	Status    int    `json:"status" form:"status"`
}

type BusinessRouteCreateResponse struct {
	RouteId int64 `json:"route_id"`
}

type BusinessRouteUpdateRequest struct {
	RouteId   int64  `json:"route_id" form:"route_id"`
	RouteName string `json:"route_name" form:"route_name"`
	AAreaId   int64  `json:"a_area_id" form:"a_area_id"`
	BAreaId   int64  `json:"b_area_id" form:"b_area_id"`
	Status    int    `json:"status" form:"status"`
}

type BusinessRouteUpdateResponse struct{}

type BusinessRouteGetRequest struct {
	RouteId int64 `json:"route_id" form:"route_id"`
}

type BusinessRouteGetResponse struct {
	Route *BusinessRouteItem `json:"route"`
}

type BusinessRouteDisableRequest struct {
	RouteId int64 `json:"route_id" form:"route_id"`
}

type BusinessRouteDisableResponse struct{}

type BusinessRouteEnableRequest struct {
	RouteId int64 `json:"route_id" form:"route_id"`
}

type BusinessRouteEnableResponse struct{}

type BusinessRouteDeleteRequest struct {
	RouteId int64 `json:"route_id" form:"route_id"`
}

type BusinessRouteDeleteResponse struct{}

type BusinessAreaActiveItem struct {
	AreaId   int64  `json:"area_id"`
	AreaName string `json:"area_name"`
}

type BusinessAreaListActiveRequest struct{}

type BusinessAreaListActiveResponse struct {
	List []*BusinessAreaActiveItem `json:"list"`
}
