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

	authGroup := engine.Group("/auth")
	longgin.RegisterJsonController(authGroup, &authController.AuthController{})

	userRoot := engine.Group("/user", auth.Middleware)
	longgin.RegisterJsonController(userRoot, &user.UserController{})
	longgin.RegisterJsonController(userRoot.Group("/demo"), &user.DemoController{})

	yangfenRoot := engine.Group("/yangfen", auth.Middleware)
	longgin.RegisterJsonController(yangfenRoot, &yangfen.YangfenController{})

	settingsRoot := engine.Group("/settings", auth.Middleware)
	longgin.RegisterJsonController(settingsRoot, &settings.SettingsController{})

	indexRoot := engine.Group("/index", auth.Middleware)
	longgin.RegisterJsonController(indexRoot, &index.IndexController{})

	sqliteLongRoot := engine.Group("/sqlite_long", auth.Middleware)
	longgin.RegisterJsonController(sqliteLongRoot, &sqlite_long.SqliteLongController{})

	userManagementRoot := engine.Group("/user_management", auth.Middleware)
	longgin.RegisterJsonController(userManagementRoot, &userManagementController.UserManagementController{})

	apiCatcherRoot := engine.Group("/api_catcher")
	longgin.RegisterJsonController(apiCatcherRoot, &apiCatcherController.ApiCatcherController{})

	monitorRoot := engine.Group("/monitor", auth.Middleware)
	longgin.RegisterJsonController(monitorRoot, &monitorController.MonitorController{})

	longStoreRoot := engine.Group("/long_store", auth.Middleware)
	longgin.RegisterJsonController(longStoreRoot, &longStoreController.LongStoreController{})

	ppzRoot := engine.Group("/ppz", auth.Middleware)
	longgin.RegisterJsonController(ppzRoot, &ppzController.PpzController{})

	ppzMapRoot := engine.Group("/ppz/ppz_map", auth.Middleware)
	longgin.RegisterJsonController(ppzMapRoot, &ppzController.PpzMapController{})

	ppzAdminRoot := engine.Group("/ppz_admin", auth.Middleware)
	longgin.RegisterJsonController(ppzAdminRoot, &ppzController.PpzAdminController{})

	longDocRoot := engine.Group("/long_doc", auth.Middleware)
	longgin.RegisterJsonController(longDocRoot, &longDocController.LongDocController{})
}
