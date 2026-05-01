package ppz

import "encoding/json"

type UploadAddressRequest struct {
	AddressId int64           `json:"address_id" form:"address_id"`
	MapType   int             `json:"map_type" form:"map_type"`
	Remark    string          `json:"remark" form:"remark"`
	GaodeData json.RawMessage `json:"gaode_data" form:"gaode_data"`
}

type UploadAddressResponse struct {
	AddressId int64 `json:"address_id"`
}

type AddressListRequest struct {
	MapType int `json:"map_type" form:"map_type"`
}

type AddressListResponse struct {
	List      []*AddressListItem `json:"list"`
	StartList []*AddressListItem `json:"start_list,omitempty"`
	DestList  []*AddressListItem `json:"dest_list,omitempty"`
}

type AddressListItem struct {
	AddressId int64           `json:"address_id"`
	MapType   int             `json:"map_type"`
	Remark    string          `json:"remark"`
	GaodeData json.RawMessage `json:"gaode_data"`
	Sort      int64           `json:"sort"`
}

type UpdateAddressSortRequest struct {
	AddressId int64 `json:"address_id" form:"address_id"`
	NewSort   int64 `json:"new_sort" form:"new_sort"`
}

type UpdateAddressSortResponse struct{}

type DeleteAddressRequest struct {
	AddressId int64 `json:"address_id" form:"address_id"`
}

type DeleteAddressResponse struct{}

type GetAddressDetailRequest struct {
	AddressId int64 `json:"address_id" form:"address_id"`
}

type GetAddressDetailResponse struct {
	AddressId int64           `json:"address_id"`
	MapType   int             `json:"map_type"`
	Remark    string          `json:"remark"`
	GaodeData json.RawMessage `json:"gaode_data"`
	Sort      int64           `json:"sort"`
}
