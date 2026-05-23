package tests

import (
	"testing"

	gaodeCs "github.com/armylong/armylong-go/internal/cs/gaode"
	"github.com/stretchr/testify/assert"
)

func TestGaodeProxyRequest(t *testing.T) {
	req := &gaodeCs.GaodeProxyRequest{
		Api: "regeo",
		Query: map[string]string{
			"location": "116.397428,39.90923",
		},
	}
	assert.Equal(t, "regeo", req.Api)
	assert.Equal(t, "116.397428,39.90923", req.Query["location"])
}

func TestGaodeGetMapKeyRequest(t *testing.T) {
	req := &gaodeCs.GetGaodeMapKeyRequest{}
	assert.NotNil(t, req)
}

func TestGaodeProxyResponse(t *testing.T) {
	raw := gaodeCs.GaodeProxyResponse(`{"status":"1"}`)
	assert.Contains(t, string(raw), "status")
}
