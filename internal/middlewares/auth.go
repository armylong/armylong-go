package middlewares

import (
	"context"
	"time"

	"github.com/armylong/armylong-go/internal/model/user"
	libAuth "github.com/armylong/go-library/service/auth"
	"github.com/armylong/go-library/service/longgin"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UID            int64  `json:"uid"`
	Name           string `json:"name"`
	DeviceType     string `json:"device_type"`
	UserPermission int    `json:"user_permission"`
	jwt.RegisteredClaims
}

type LoginUserInfo struct {
	*user.TbUser
	UserPermission int
}

var (
	loginUserInfoCache = libAuth.NewSyncMapCache[*LoginUserInfo]()
	jwtConfig          = libAuth.JWTConfig{
		Secret: "armylong-secret-key-2024",
		Issuer: "armylong",
	}
	middlewareConfig = libAuth.MiddlewareConfig[*LoginUserInfo]{
		JWTConfig:    jwtConfig,
		Cache:        loginUserInfoCache,
		UserLoader:   loadUserByToken,
		GetUID:       func(u *LoginUserInfo) int64 { return u.Uid },
		IsZero:       func(u *LoginUserInfo) bool { return u == nil },
		Unauthorized: libAuth.DefaultUnauthorized,
	}
)

func GenerateToken(uid int64, name string, deviceType string, userPermission int, expireDuration time.Duration) (string, int64, error) {
	expireAt := time.Now().Add(expireDuration)
	claims := &Claims{
		UID:            uid,
		Name:           name,
		DeviceType:     deviceType,
		UserPermission: userPermission,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expireAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    jwtConfig.Issuer,
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(jwtConfig.Secret))
	if err != nil {
		return "", 0, err
	}
	return tokenString, expireAt.Unix(), nil
}

func ParseToken(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(jwtConfig.Secret), nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, jwt.ErrTokenInvalidClaims
}

func loadUserByToken(token string) (*LoginUserInfo, error) {
	tokenRecord, err := user.TbUserTokenModel.GetByToken(token)
	if err != nil || tokenRecord == nil {
		return nil, err
	}

	if libAuth.IsTokenExpired(tokenRecord.ExpireAt) {
		return nil, nil
	}

	u, err := user.TbUserModel.GetByUid(tokenRecord.Uid)
	if err != nil || u == nil {
		return nil, err
	}

	permission := user.TbAdminUserModel.GetUserPermission(u.Uid)
	return &LoginUserInfo{
		TbUser:         u,
		UserPermission: permission,
	}, nil
}

func Middleware(ctx *gin.Context) {
	libAuth.Middleware(middlewareConfig)(ctx)
}

func RequireAdmin(ctx *gin.Context) {
	libAuth.RequirePermission(func(u *LoginUserInfo) bool {
		return u.UserPermission >= user.UserPermissionAdmin
	}, libAuth.DefaultForbidden)(ctx)
}

func RequireSuperAdmin(ctx *gin.Context) {
	libAuth.RequirePermission(func(u *LoginUserInfo) bool {
		return u.UserPermission >= user.UserPermissionSuperAdmin
	}, libAuth.DefaultForbidden)(ctx)
}

func GetLoginUser(ctx *gin.Context) *LoginUserInfo {
	return libAuth.GetLoginUser[*LoginUserInfo](ctx)
}

func GetLoginUID(ctx *gin.Context) int64 {
	return libAuth.GetLoginUID(ctx)
}

func GetLoginToken(ctx *gin.Context) string {
	return libAuth.GetLoginToken(ctx)
}

func SetCache(token string, info *LoginUserInfo) {
	loginUserInfoCache.Set(token, info)
}

func DeleteCache(token string) {
	loginUserInfoCache.Delete(token)
}

func DeleteCacheByTokens(tokens []string) {
	loginUserInfoCache.DeleteByTokens(tokens)
}

func ClearCacheByUID(uid int64) {
	loginUserInfoCache.ClearByUID(uid, func(u *LoginUserInfo) int64 { return u.Uid })
}

func GetCache(token string) *LoginUserInfo {
	return loginUserInfoCache.Get(token)
}

func GetJWTConfig() libAuth.JWTConfig {
	return jwtConfig
}

func GetLoginUIDFromContext(ctx context.Context) int64 {
	ginContext, err := longgin.GetGinContext(ctx)
	if err != nil {
		return 0
	}
	return GetLoginUID(ginContext)
}

func GetLoginUserFromContext(ctx context.Context) *LoginUserInfo {
	ginContext, err := longgin.GetGinContext(ctx)
	if err != nil {
		return nil
	}
	return GetLoginUser(ginContext)
}
