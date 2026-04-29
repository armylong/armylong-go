// Package ppz 提供拼拼车地图相关的请求/响应参数定义
package ppz

import "encoding/json"

type GetGaodeMapKeyRequest struct{}

type GetGaodeMapKeyResponse struct {
	Key string `json:"key"` // 高德地图Key
}

type GetRegeoRequest struct {
	Lng float64 `json:"lng" form:"lng"` // 经度
	Lat float64 `json:"lat" form:"lat"` // 纬度
}

type GetRegeoResponse struct {
	Name         string                 `json:"name"`          // POI名称
	Address      string                 `json:"address"`       // 格式化地址
	Province     string                 `json:"province"`      // 省
	City         string                 `json:"city"`          // 市
	District     string                 `json:"district"`      // 区
	Township     string                 `json:"township"`      // 乡镇
	Street       string                 `json:"street"`        // 街道
	StreetNumber string                 `json:"street_number"` // 门牌号
	Adcode       string                 `json:"adcode"`        // 行政区编码
	Citycode     string                 `json:"citycode"`      // 城市编码
	Location     *RegeoLocation         `json:"location"`      // 经纬度
	Pois         []*RegeoPoi            `json:"pois"`          // 附近POI列表
	Raw          map[string]interface{} `json:"raw"`           // 原始响应
}

type RegeoLocation struct {
	Lng float64 `json:"lng"` // 经度
	Lat float64 `json:"lat"` // 纬度
}

type RegeoPoi struct {
	Name     string         `json:"name"`     // POI名称
	Address  string         `json:"address"`  // 地址
	Location *RegeoLocation `json:"location"` // 经纬度
	Type     string         `json:"type"`     // 类型
	Tel      string         `json:"tel"`      // 电话
	Distance int            `json:"distance"` // 距离
}

type SearchPoiRequest struct {
	Keyword  string  `json:"keyword" form:"keyword"`     // 搜索关键字
	City     string  `json:"city" form:"city"`           // 城市（可选，默认全国）
	Page     int     `json:"page" form:"page"`           // 页码，从1开始
	PageSize int     `json:"page_size" form:"page_size"` // 每页条数
	Lng      float64 `json:"lng" form:"lng"`             // 当前经度（可选，用于排序）
	Lat      float64 `json:"lat" form:"lat"`             // 当前纬度（可选，用于排序）
}

type SearchPoiResponse struct {
	Count int          `json:"count"` // 总数
	List  []*SearchPoi `json:"list"`  // POI列表
}

type SearchPoi struct {
	Id       string         `json:"id"`       // POI ID
	Name     string         `json:"name"`     // 名称
	Address  string         `json:"address"`  // 地址
	Location *RegeoLocation `json:"location"` // 经纬度
	Type     string         `json:"type"`     // 类型
	Tel      string         `json:"tel"`      // 电话
	Province string         `json:"province"` // 省
	City     string         `json:"city"`     // 市
	District string         `json:"district"` // 区
	Adcode   string         `json:"adcode"`   // 行政区编码
	Citycode string         `json:"citycode"` // 城市编码
	Distance int            `json:"distance"` // 距离（米）
}

type UploadAddressRequest struct {
	AddressId int64           `json:"address_id" form:"address_id"` // 地址ID（有则更新，无则新增）
	MapType   int             `json:"map_type" form:"map_type"`     // 地图类型：1-出发地，2-目的地（必填）
	Remark    string          `json:"remark" form:"remark"`         // 备注
	GaodeData json.RawMessage `json:"gaode_data" form:"gaode_data"` // 高德地图数据（JSON格式，必填）
}

type UploadAddressResponse struct {
	AddressId int64 `json:"address_id"` // 地址ID
}

type AddressListRequest struct {
	MapType int `json:"map_type" form:"map_type"` // 地图类型：0-全部，1-出发地，2-目的地
}

type AddressListResponse struct {
	StartList []*AddressListItem `json:"start_list"` // 出发地列表
	DestList  []*AddressListItem `json:"dest_list"`  // 目的地列表
}

type AddressListItem struct {
	AddressId int64           `json:"address_id"` // 地址ID
	MapType   int             `json:"map_type"`   // 地图类型
	Remark    string          `json:"remark"`     // 备注
	GaodeData json.RawMessage `json:"gaode_data"` // 高德地图数据
	Sort      int64           `json:"sort"`       // 排序
}

type UpdateAddressSortRequest struct {
	AddressId int64 `json:"address_id" form:"address_id"` // 地址ID（必填）
	NewSort   int64 `json:"new_sort" form:"new_sort"`     // 新排序值（必填）
}

type UpdateAddressSortResponse struct{}

type DeleteAddressRequest struct {
	AddressId int64 `json:"address_id" form:"address_id"` // 地址ID（必填）
}

type DeleteAddressResponse struct{}

type GetAddressDetailRequest struct {
	AddressId int64 `json:"address_id" form:"address_id"` // 地址ID（必填）
}

type GetAddressDetailResponse struct {
	AddressId int64           `json:"address_id"` // 地址ID
	MapType   int             `json:"map_type"`   // 地图类型
	Remark    string          `json:"remark"`     // 备注
	GaodeData json.RawMessage `json:"gaode_data"` // 高德地图数据
	Sort      int64           `json:"sort"`       // 排序
}

type SearchDistrictRequest struct {
	Keyword     string `json:"keyword" form:"keyword"`       // 搜索关键字
	Level       string `json:"level" form:"level"`           // 行政级别：country/province/city/district/street
	Subdistrict int    `json:"subdistrict" form:"subdistrict"` // 下级行政区级数：0-3
	Extensions  string `json:"extensions" form:"extensions"` // 返回结果控制：base（基本信息）/all（包含边界）
	Filter      string `json:"filter" form:"filter"`         // 按照行政区划过滤，只获取指定行政区划范围内的下级行政区划
}

type SearchDistrictResponse struct {
	Districts []*DistrictInfo `json:"districts"` // 行政区列表
}

type DistrictInfo struct {
	Name       string          `json:"name"`        // 行政区名称
	Adcode     string          `json:"adcode"`      // 行政区编码
	Citycode   string          `json:"citycode"`    // 城市编码
	Center     string          `json:"center"`      // 中心点坐标
	Level      string          `json:"level"`       // 行政级别
	Boundaries []string        `json:"boundaries"`  // 边界坐标数组（extensions=all 时返回）
	Districts  []*DistrictInfo `json:"districts"`   // 下级行政区列表
}
