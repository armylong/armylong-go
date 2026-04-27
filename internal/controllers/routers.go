package controllers

import (
	"errors"
	"net/http"

	"github.com/armylong/armylong-go/internal/common/auth"
	apiCatcherController "github.com/armylong/armylong-go/internal/controllers/api_catcher"
	authController "github.com/armylong/armylong-go/internal/controllers/auth"
	"github.com/armylong/armylong-go/internal/controllers/index"
	longDocController "github.com/armylong/armylong-go/internal/controllers/long_doc"
	longStoreController "github.com/armylong/armylong-go/internal/controllers/long_store"
	monitorController "github.com/armylong/armylong-go/internal/controllers/monitor"
	ppzController "github.com/armylong/armylong-go/internal/controllers/ppz"
	"github.com/armylong/armylong-go/internal/controllers/settings"
	"github.com/armylong/armylong-go/internal/controllers/sqlite_long"
	"github.com/armylong/armylong-go/internal/controllers/user"
	userManagementController "github.com/armylong/armylong-go/internal/controllers/user_management"
	"github.com/armylong/armylong-go/internal/controllers/yangfen"

	"github.com/armylong/go-library/service/longgin"
	"github.com/gin-gonic/gin"
)

func RegisterRouters(engine *gin.Engine) {

	engine.LoadHTMLGlob(`./templates/*.gohtml`)

	engine.Static("/static", "./static")

	engine.Any(`/`, homepage)

	engine.NoRoute(func(ctx *gin.Context) {
		ctx.JSON(http.StatusNotFound, longgin.ErrorWithContext(ctx, errors.New("not found"), longgin.CodeNotFound))
	})

	// ==================== 无需登录 ====================
	authGroup := engine.Group("/auth")
	longgin.RegisterJsonController(authGroup, &authController.AuthController{})

	apiCatcherRoot := engine.Group("/api_catcher")
	longgin.RegisterJsonController(apiCatcherRoot, &apiCatcherController.ApiCatcherController{})

	// ==================== 登录即可访问 ====================
	publicGroup := engine.Group("", auth.Middleware)

	longgin.RegisterJsonController(publicGroup.Group("/user"), &user.UserController{})
	longgin.RegisterJsonController(publicGroup.Group("/user/demo"), &user.DemoController{})
	longgin.RegisterJsonController(publicGroup.Group("/yangfen"), &yangfen.YangfenController{})
	longgin.RegisterJsonController(publicGroup.Group("/index"), &index.IndexController{})
	longgin.RegisterJsonController(publicGroup.Group("/long_store"), &longStoreController.LongStoreController{})
	longgin.RegisterJsonController(publicGroup.Group("/ppz"), &ppzController.PpzController{})
	longgin.RegisterJsonController(publicGroup.Group("/ppz/ppz_map"), &ppzController.PpzMapController{})
	longgin.RegisterJsonController(publicGroup.Group("/long_doc"), &longDocController.LongDocController{})

	// ==================== 管理员及以上 ====================
	adminGroup := engine.Group("", auth.Middleware, auth.RequireAdmin)

	longgin.RegisterJsonController(adminGroup.Group("/ppz_admin"), &ppzController.PpzAdminController{})
	longgin.RegisterJsonController(adminGroup.Group("/user_management"), &userManagementController.UserManagementController{})

	// ==================== 仅超级管理员 ====================
	superAdminGroup := engine.Group("", auth.Middleware, auth.RequireSuperAdmin)

	longgin.RegisterJsonController(superAdminGroup.Group("/monitor"), &monitorController.MonitorController{})
	longgin.RegisterJsonController(superAdminGroup.Group("/sqlite_long"), &sqlite_long.SqliteLongController{})
	longgin.RegisterJsonController(superAdminGroup.Group("/settings"), &settings.SettingsController{})
}
