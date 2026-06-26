package session_data

import (
	"context"
	"net/http"

	sessionDataBiz "github.com/armylong/armylong-go/internal/business/session_data"
	sessionDataCs "github.com/armylong/armylong-go/internal/cs/session_data"
	desktopModel "github.com/armylong/armylong-go/internal/model/desktop"
	userModel "github.com/armylong/armylong-go/internal/model/user"
	"github.com/armylong/armylong-go/internal/middlewares"
	"github.com/gin-gonic/gin"
	"github.com/armylong/go-library/service/longgin"
)

// 会话数据控制器
type SessionDataController struct{}

// 按key列表拉取会话数据
func (c *SessionDataController) ActionSessionData(ctx context.Context, req *sessionDataCs.SessionDataRequest) (sessionDataCs.SessionDataResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	data, err := sessionDataBiz.SessionDataBusiness.GetSessionData(ctx, uid, req.Keys)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// 校验当前用户是否有权限访问指定应用
func (c *SessionDataController) ActionCheckAppPermission(ctx *gin.Context, req *sessionDataCs.CheckAppPermissionRequest) {
	// 根据URL查找应用
	app, err := desktopModel.TbAppModel.GetByUrl(req.Url)
	if err != nil || app == nil {
		// 应用不存在，允许访问（路由组中间件已提供基础保护）
		ctx.AbortWithStatusJSON(http.StatusOK, longgin.Success(nil))
		return
	}

	// 获取当前用户权限等级
	loginUser := middlewares.GetLoginUser(ctx)
	userPermission := userModel.UserPermissionNormal
	if loginUser != nil {
		userPermission = loginUser.UserPermission
	}

	// 权限不足，返回403
	if userPermission < app.Permission {
		ctx.AbortWithStatusJSON(http.StatusOK, gin.H{
			"code":    -403,
			"message": "无访问权限",
		})
		return
	}

	ctx.AbortWithStatusJSON(http.StatusOK, longgin.Success(nil))
}
