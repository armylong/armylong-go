package tests

import (
	"context"
	"testing"

	apiCatcherBiz "github.com/armylong/armylong-go/internal/business/api_catcher"
	apiCatcherCs "github.com/armylong/armylong-go/internal/cs/api_catcher"
	"github.com/stretchr/testify/assert"
)

func TestApiCatcherUpload(t *testing.T) {
	req := &apiCatcherCs.UploadRequest{
		FilterList: []string{"filter1", "filter2"},
		ApiData:    map[string]interface{}{"key": "value"},
	}

	id, err := apiCatcherBiz.ApiCatcherBusiness.Upload(context.Background(), req)
	assert.NoError(t, err)
	assert.Greater(t, id, int64(0))
}

func TestApiCatcherList(t *testing.T) {
	records, total, err := apiCatcherBiz.ApiCatcherBusiness.List(context.Background(), 10, 0)
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, total, 0)
	assert.NotNil(t, records)
}

func TestApiCatcherGetByIdNonExist(t *testing.T) {
	_, err := apiCatcherBiz.ApiCatcherBusiness.GetById(context.Background(), 99999999)
	assert.Error(t, err)
}
