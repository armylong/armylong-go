// Package ppz 提供拼拼坐地图相关的业务逻辑
package ppz

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	ppzCs "github.com/armylong/armylong-go/internal/cs/ppz"
	confLibrary "github.com/armylong/go-library/service/conf"
)

type ppzMapBusiness struct{}

var PpzMapBusiness = &ppzMapBusiness{}

// GetRegeo 逆地理编码（经纬度转地址）
func (b *ppzMapBusiness) GetRegeo(ctx context.Context, req *ppzCs.GetRegeoRequest) (*ppzCs.GetRegeoResponse, error) {
	key := confLibrary.GetString("gaode-map-ppz-server.key")
	if key == "" {
		key = confLibrary.GetString("gaode_map.key")
	}
	if key == "" {
		return nil, fmt.Errorf("高德地图Key未配置")
	}

	location := fmt.Sprintf("%.6f,%.6f", req.Lng, req.Lat)

	params := url.Values{}
	params.Set("key", key)
	params.Set("location", location)
	params.Set("radius", "1000")
	params.Set("extensions", "all")
	params.Set("poitype", "")
	params.Set("roadlevel", "0")

	apiURL := fmt.Sprintf("https://restapi.amap.com/v3/geocode/regeo?%s", params.Encode())

	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("请求高德API失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取高德API响应失败: %w", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析高德API响应失败: %w", err)
	}

	response := &ppzCs.GetRegeoResponse{
		Location: &ppzCs.RegeoLocation{
			Lng: req.Lng,
			Lat: req.Lat,
		},
		Raw: result,
	}

	if status, ok := result["status"].(string); ok && status != "1" {
		return response, nil
	}

	if regeocode, ok := result["regeocode"].(map[string]interface{}); ok {
		if formattedAddress, ok := regeocode["formatted_address"].(string); ok {
			response.Address = formattedAddress
		}

		if addressComponent, ok := regeocode["addressComponent"].(map[string]interface{}); ok {
			response.Province = getStringFromMap(addressComponent, "province")
			response.City = getStringFromMap(addressComponent, "city")
			if response.City == "" {
				response.City = response.Province
			}
			response.District = getStringFromMap(addressComponent, "district")
			response.Township = getStringFromMap(addressComponent, "township")
			response.Street = getStringFromMap(addressComponent, "streetNumber", "street")
			response.StreetNumber = getStringFromMap(addressComponent, "streetNumber", "number")
			response.Adcode = getStringFromMap(addressComponent, "adcode")
			response.Citycode = getStringFromMap(addressComponent, "citycode")
		}

		if pois, ok := regeocode["pois"].([]interface{}); ok && len(pois) > 0 {
			response.Pois = make([]*ppzCs.RegeoPoi, 0, len(pois))
			for _, p := range pois {
				if poi, ok := p.(map[string]interface{}); ok {
					poiItem := &ppzCs.RegeoPoi{
						Name:    getStringFromMap(poi, "name"),
						Address: getStringFromMap(poi, "address"),
						Type:    getStringFromMap(poi, "type"),
						Tel:     getStringFromMap(poi, "tel"),
					}

					if locationStr := getStringFromMap(poi, "location"); locationStr != "" {
						parts := strings.Split(locationStr, ",")
						if len(parts) == 2 {
							if lng, err := strconv.ParseFloat(parts[0], 64); err == nil {
								if lat, err := strconv.ParseFloat(parts[1], 64); err == nil {
									poiItem.Location = &ppzCs.RegeoLocation{Lng: lng, Lat: lat}
								}
							}
						}
					}

					if distanceStr := getStringFromMap(poi, "distance"); distanceStr != "" {
						if dist, err := strconv.Atoi(distanceStr); err == nil {
							poiItem.Distance = dist
						}
					}

					response.Pois = append(response.Pois, poiItem)
				}
			}

			if len(response.Pois) > 0 && response.Pois[0].Name != "" {
				response.Name = response.Pois[0].Name
			}
		}
	}

	return response, nil
}

func getStringFromMap(m map[string]interface{}, keys ...string) string {
	for _, key := range keys {
		if val, ok := m[key]; ok {
			if strVal, ok := val.(string); ok {
				return strVal
			}
			if nested, ok := val.(map[string]interface{}); ok {
				for _, v := range nested {
					if strVal, ok := v.(string); ok {
						return strVal
					}
				}
			}
		}
	}
	return ""
}

func getIntFromMap(m map[string]interface{}, key string) int {
	if val, ok := m[key]; ok {
		switch v := val.(type) {
		case float64:
			return int(v)
		case int:
			return v
		case string:
			if i, err := strconv.Atoi(v); err == nil {
				return i
			}
		}
	}
	return 0
}

func (b *ppzMapBusiness) SearchPoi(ctx context.Context, req *ppzCs.SearchPoiRequest) (*ppzCs.SearchPoiResponse, error) {
	key := confLibrary.GetString("gaode-map-ppz-server.key")
	if key == "" {
		key = confLibrary.GetString("gaode_map.key")
	}
	if key == "" {
		return nil, fmt.Errorf("高德地图Key未配置")
	}

	params := url.Values{}
	params.Set("key", key)
	params.Set("keywords", req.Keyword)
	params.Set("city", req.City)
	params.Set("citylimit", "false")
	params.Set("output", "json")

	if req.Page > 0 {
		params.Set("page", strconv.Itoa(req.Page))
	}
	if req.PageSize > 0 {
		params.Set("offset", strconv.Itoa(req.PageSize))
	}

	if req.Lng != 0 && req.Lat != 0 {
		params.Set("location", fmt.Sprintf("%.6f,%.6f", req.Lng, req.Lat))
		params.Set("sortrule", "distance")
	}

	apiURL := fmt.Sprintf("https://restapi.amap.com/v3/place/text?%s", params.Encode())

	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("请求高德API失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取高德API响应失败: %w", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析高德API响应失败: %w", err)
	}

	response := &ppzCs.SearchPoiResponse{
		Count: 0,
		List:  make([]*ppzCs.SearchPoi, 0),
	}

	if status, ok := result["status"].(string); ok && status != "1" {
		return response, nil
	}

	if count, ok := result["count"].(string); ok {
		if c, err := strconv.Atoi(count); err == nil {
			response.Count = c
		}
	}

	if pois, ok := result["pois"].([]interface{}); ok && len(pois) > 0 {
		for _, p := range pois {
			if poi, ok := p.(map[string]interface{}); ok {
				poiItem := &ppzCs.SearchPoi{
					Id:       getStringFromMap(poi, "id"),
					Name:     getStringFromMap(poi, "name"),
					Address:  getStringFromMap(poi, "address"),
					Type:     getStringFromMap(poi, "type"),
					Tel:      getStringFromMap(poi, "tel"),
					Province: getStringFromMap(poi, "pname"),
					City:     getStringFromMap(poi, "cityname"),
					District: getStringFromMap(poi, "adname"),
					Adcode:   getStringFromMap(poi, "adcode"),
					Citycode: getStringFromMap(poi, "citycode"),
					Distance: getIntFromMap(poi, "distance"),
				}

				if locationStr := getStringFromMap(poi, "location"); locationStr != "" {
					parts := strings.Split(locationStr, ",")
					if len(parts) == 2 {
						if lng, err := strconv.ParseFloat(parts[0], 64); err == nil {
							if lat, err := strconv.ParseFloat(parts[1], 64); err == nil {
								poiItem.Location = &ppzCs.RegeoLocation{Lng: lng, Lat: lat}
							}
						}
					}
				}

				response.List = append(response.List, poiItem)
			}
		}
	}

	return response, nil
}
