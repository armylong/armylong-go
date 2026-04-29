package gaode

import "encoding/json"

type GetGaodeMapKeyRequest struct{}

type GetGaodeMapKeyResponse struct {
	Key string `json:"key"`
}

type GaodeProxyRequest struct {
	Api    string            `json:"api" form:"api"`
	Header map[string]string `json:"header" form:"header"`
	Query  map[string]string `json:"query" form:"query"`
	Body   map[string]string `json:"body" form:"body"`
}

type GaodeProxyResponse = json.RawMessage
