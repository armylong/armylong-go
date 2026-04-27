// Package ppz 提供拼拼车地图相关的请求/响应参数定义
package ppz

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
	Name     string        `json:"name"`      // POI名称
	Address  string        `json:"address"`   // 地址
	Location *RegeoLocation `json:"location"` // 经纬度
	Type     string        `json:"type"`      // 类型
	Tel      string        `json:"tel"`       // 电话
	Distance int           `json:"distance"`  // 距离
}

type SearchPoiRequest struct {
	Keyword  string  `json:"keyword" form:"keyword"`   // 搜索关键字
	City     string  `json:"city" form:"city"`         // 城市（可选，默认全国）
	Page     int     `json:"page" form:"page"`         // 页码，从1开始
	PageSize int     `json:"page_size" form:"page_size"` // 每页条数
	Lng      float64 `json:"lng" form:"lng"`           // 当前经度（可选，用于排序）
	Lat      float64 `json:"lat" form:"lat"`           // 当前纬度（可选，用于排序）
}

type SearchPoiResponse struct {
	Count int          `json:"count"` // 总数
	List  []*SearchPoi `json:"list"`  // POI列表
}

type SearchPoi struct {
	Id         string        `json:"id"`         // POI ID
	Name       string        `json:"name"`       // 名称
	Address    string        `json:"address"`    // 地址
	Location   *RegeoLocation `json:"location"`  // 经纬度
	Type       string        `json:"type"`       // 类型
	Tel        string        `json:"tel"`        // 电话
	Province   string        `json:"province"`   // 省
	City       string        `json:"city"`       // 市
	District   string        `json:"district"`   // 区
	Adcode     string        `json:"adcode"`     // 行政区编码
	Citycode   string        `json:"citycode"`   // 城市编码
	Distance   int           `json:"distance"`   // 距离（米）
}
