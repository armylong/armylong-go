package feishu

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"os"

	libraryFeishu "github.com/armylong/go-library/service/feishu"
	"github.com/armylong/go-library/service/redis"
)

type fsConfigBusiness struct{}

var FsConfigBusiness = &fsConfigBusiness{}

const (
	RedisKeyAppId     = "FEISHU_ROBOT_APP_ID"
	RedisKeyAppSecret = "FEISHU_ROBOT_APP_SECRET"
)

var aesKey = []byte("feishu_config_16")

func (b *fsConfigBusiness) GetConfig() (appId string, appSecretMasked string) {
	redisClient := redis.GetClient("default")
	ctx := context.Background()

	appId, _ = redisClient.Get(ctx, RedisKeyAppId).Result()
	encryptedSecret, _ := redisClient.Get(ctx, RedisKeyAppSecret).Result()

	if appId == "" {
		return "", ""
	}

	if encryptedSecret != "" {
		secret, err := aesDecrypt(encryptedSecret)
		if err == nil {
			appSecretMasked = maskSecret(secret)
		}
	}

	return appId, appSecretMasked
}

func (b *fsConfigBusiness) SaveConfig(appId, appSecret string) error {
	if appId == "" {
		return errors.New("App ID不能为空")
	}
	if appSecret == "" {
		return errors.New("App Secret不能为空")
	}

	redisClient := redis.GetClient("default")
	ctx := context.Background()
	encryptedSecret, err := aesEncrypt(appSecret)
	if err != nil {
		return errors.New("加密App Secret失败")
	}

	redisClient.Set(ctx, RedisKeyAppId, appId, 0)
	redisClient.Set(ctx, RedisKeyAppSecret, encryptedSecret, 0)

	os.Setenv(RedisKeyAppId, appId)
	os.Setenv(RedisKeyAppSecret, appSecret)

	libraryFeishu.ResetFsConfig()
	libraryFeishu.ResetFeishuSDK()

	return nil
}

func SyncConfigFromRedis() {
	redisClient := redis.GetClient("default")
	ctx := context.Background()

	appId, _ := redisClient.Get(ctx, RedisKeyAppId).Result()
	encryptedSecret, _ := redisClient.Get(ctx, RedisKeyAppSecret).Result()

	if appId != "" {
		os.Setenv(RedisKeyAppId, appId)
	}

	if encryptedSecret != "" {
		secret, err := aesDecrypt(encryptedSecret)
		if err == nil {
			os.Setenv(RedisKeyAppSecret, secret)
		}
	}
}

func (b *fsConfigBusiness) ValidateConfig() (bool, string) {
	SyncConfigFromRedis()
	return libraryFeishu.ValidateAppConfig()
}

func (b *fsConfigBusiness) HasUserAccessToken() bool {
	redisClient := redis.GetClient("default")
	ctx := context.Background()
	token, err := redisClient.Get(ctx, libraryFeishu.UserAccessTokenCacheKey).Result()
	return err == nil && token != ""
}

func (b *fsConfigBusiness) DeleteConfig() error {
	redisClient := redis.GetClient("default")
	ctx := context.Background()

	redisClient.Del(ctx, RedisKeyAppId)
	redisClient.Del(ctx, RedisKeyAppSecret)
	redisClient.Del(ctx, libraryFeishu.UserAccessTokenCacheKey)
	redisClient.Del(ctx, libraryFeishu.UserAccessTokenRefreshCacheKey)

	os.Unsetenv(RedisKeyAppId)
	os.Unsetenv(RedisKeyAppSecret)

	libraryFeishu.ResetFsConfig()
	libraryFeishu.ResetFeishuSDK()

	return nil
}

func maskSecret(secret string) string {
	if len(secret) <= 7 {
		return "****"
	}
	return secret[:4] + "****" + secret[len(secret)-3:]
}

func aesEncrypt(plaintext string) (string, error) {
	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func aesDecrypt(encrypted string) (string, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", errors.New("密文太短")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}
