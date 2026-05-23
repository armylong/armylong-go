package tests

import (
	"testing"

	"github.com/armylong/armylong-go/internal/middlewares"
	"github.com/stretchr/testify/assert"
)

func TestGenerateAndParseToken(t *testing.T) {
	token, expireAt, err := middlewares.GenerateToken(1, "testuser", "pc", 0, 3600*1e9)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)
	assert.Greater(t, expireAt, int64(0))

	claims, err := middlewares.ParseToken(token)
	assert.NoError(t, err)
	assert.Equal(t, int64(1), claims.UID)
	assert.Equal(t, "testuser", claims.Name)
	assert.Equal(t, "pc", claims.DeviceType)
	assert.Equal(t, 0, claims.UserPermission)
}

func TestParseInvalidToken(t *testing.T) {
	_, err := middlewares.ParseToken("invalid.token.string")
	assert.Error(t, err)
}

func TestGenerateTokenWithAdminPermission(t *testing.T) {
	token, _, err := middlewares.GenerateToken(2, "admin", "mobile", 2, 3600*1e9)
	assert.NoError(t, err)

	claims, err := middlewares.ParseToken(token)
	assert.NoError(t, err)
	assert.Equal(t, int64(2), claims.UID)
	assert.Equal(t, 2, claims.UserPermission)
}

func TestTokenCache(t *testing.T) {
	token, _, _ := middlewares.GenerateToken(99, "cacheuser", "pc", 0, 3600*1e9)

	info := &middlewares.LoginUserInfo{
		UserPermission: 1,
	}
	middlewares.SetCache(token, info)

	cached := middlewares.GetCache(token)
	assert.NotNil(t, cached)
	assert.Equal(t, 1, cached.UserPermission)

	middlewares.DeleteCache(token)
	cached = middlewares.GetCache(token)
	assert.Nil(t, cached)
}

func TestGetJWTConfig(t *testing.T) {
	config := middlewares.GetJWTConfig()
	assert.NotEmpty(t, config.Secret)
	assert.NotEmpty(t, config.Issuer)
}
