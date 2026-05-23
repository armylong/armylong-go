package tests

import (
	"context"
	"testing"

	sessionDataBiz "github.com/armylong/armylong-go/internal/business/session_data"
	"github.com/stretchr/testify/assert"
)

func TestSessionDataGetUserData(t *testing.T) {
	data, err := sessionDataBiz.SessionDataBusiness.GetSessionData(context.Background(), 1, []string{"user"})
	assert.NoError(t, err)
	assert.NotNil(t, data)
}

func TestSessionDataGetPpzUserData(t *testing.T) {
	data, err := sessionDataBiz.SessionDataBusiness.GetSessionData(context.Background(), 1, []string{"ppz_user"})
	assert.NoError(t, err)
	assert.NotNil(t, data)
}

func TestSessionDataGetMultipleKeys(t *testing.T) {
	data, err := sessionDataBiz.SessionDataBusiness.GetSessionData(context.Background(), 1, []string{"user", "ppz_user"})
	assert.NoError(t, err)
	assert.NotNil(t, data)
}

func TestSessionDataInvalidKey(t *testing.T) {
	data, err := sessionDataBiz.SessionDataBusiness.GetSessionData(context.Background(), 1, []string{"invalid_key"})
	assert.NoError(t, err)
	_, exists := data["invalid_key"]
	assert.False(t, exists)
}

func TestSessionDataZeroUID(t *testing.T) {
	_, err := sessionDataBiz.SessionDataBusiness.GetSessionData(context.Background(), 0, []string{"user"})
	assert.Error(t, err)
}
