package controllers

import (
	"errors"
	"io/fs"
	"net/http"

	apiCatcherController "github.com/armylong/armylong-go/internal/controllers/api_catcher"
	feishuController "github.com/armylong/armylong-go/internal/controllers/feishu"
	gaodeController "github.com/armylong/armylong-go/internal/controllers/gaode"
	githubController "github.com/armylong/armylong-go/internal/controllers/github"
	"github.com/armylong/armylong-go/internal/controllers/index"
	longChatController "github.com/armylong/armylong-go/internal/controllers/long_chat"
	longCliController "github.com/armylong/armylong-go/internal/controllers/long_cli"
	longDocController "github.com/armylong/armylong-go/internal/controllers/long_doc"
	longStoreController "github.com/armylong/armylong-go/internal/controllers/long_store"
	longWorkController "github.com/armylong/armylong-go/internal/controllers/long_work"
	monitorController "github.com/armylong/armylong-go/internal/controllers/monitor"
	ppzController "github.com/armylong/armylong-go/internal/controllers/ppz"
	sessionDataController "github.com/armylong/armylong-go/internal/controllers/session_data"
	"github.com/armylong/armylong-go/internal/controllers/settings"
	"github.com/armylong/armylong-go/internal/controllers/sqlite_long"
	userController "github.com/armylong/armylong-go/internal/controllers/user"
	"github.com/armylong/armylong-go/internal/controllers/yangfen"
	"github.com/armylong/armylong-go/internal/middlewares"
	ws "github.com/armylong/armylong-go/internal/websocket"
	"github.com/armylong/go-library/service/longgin"
	"github.com/gin-gonic/gin"

	"html/template"

	"github.com/armylong/armylong-go/assets"
)

// 注册所有路由
func RegisterRouters(engine *gin.Engine) {

	// ↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓ 静态资源 ↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓
	// 加载模板
	// engine.LoadHTMLGlob(`./templates/*.gohtml`)
	engine.SetHTMLTemplate(template.Must(template.ParseFS(assets.FS, "templates/*.gohtml")))

	// 加载静态文件
	// engine.Static("/static", "./static")
	staticFS, err := fs.Sub(assets.FS, "static")
	if err != nil {
		panic(err)
	}
	staticHandler := http.StripPrefix("/static", http.FileServer(http.FS(staticFS)))
	engine.GET("/static/*filepath", gin.WrapH(staticHandler))
	engine.HEAD("/static/*filepath", gin.WrapH(staticHandler))

	// 加载favicon
	// engine.StaticFile("/favicon.ico", "./static/favicon.svg")
	engine.GET("/favicon.ico", func(ctx *gin.Context) {
		data, err := assets.FS.ReadFile("static/favicon.svg")
		if err != nil {
			ctx.Status(http.StatusNotFound)
			return
		}
		ctx.Data(http.StatusOK, "image/svg+xml; charset=utf-8", data)
	})
	// ↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑ 静态资源 ↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑

	// ↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓ WebSocket ↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓
	ws.Init()
	engine.GET("/ws", ws.HandleWebSocket)
	engine.GET("/ws/long_chat", ws.LongChatHandleWebSocket)
	engine.GET("/ws/long_cli_web", ws.LongCliHandleWeb)
	engine.GET("/ws/long_cli_agent", ws.LongCliHandleAgent)
	// ↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑ WebSocket ↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑

	// ↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓ 后端接口(应用商店可以升级权限<但是不能降级权限>) ↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓↓
	engine.Any(`/`, homepage)

	engine.NoRoute(func(ctx *gin.Context) {
		ctx.JSON(http.StatusNotFound, longgin.ErrorWithContext(ctx, errors.New("not found"), longgin.CodeNotFound))
	})

	// ==================== 仅超级管理员 ====================
	superAdminGroup := engine.Group("", middlewares.Middleware, middlewares.RequireSuperAdmin)

	longgin.RegisterJsonController(superAdminGroup.Group("/monitor"), &monitorController.MonitorController{})
	longgin.RegisterJsonController(superAdminGroup.Group("/sqlite_long"), &sqlite_long.SqliteLongController{})

	// ==================== 管理员及以上 ====================
	adminGroup := engine.Group("", middlewares.Middleware, middlewares.RequireAdmin)

	longgin.RegisterJsonController(adminGroup.Group("/ppz_admin"), &ppzController.PpzAdminController{})
	longgin.RegisterJsonController(adminGroup.Group("/business_area"), &ppzController.BusinessAreaController{})
	longgin.RegisterJsonController(adminGroup.Group("/business_route"), &ppzController.BusinessRouteController{})
	longgin.RegisterJsonController(adminGroup.Group("/business_area_ext"), &ppzController.BusinessAreaControllerExt{})
	longgin.RegisterJsonController(adminGroup.Group("/user_management"), &userController.UserManagementController{})
	longgin.RegisterJsonController(adminGroup.Group("/long_work/admin"), &longWorkController.AdminController{})

	// ==================== 登录即可访问 ====================
	publicGroup := engine.Group("", middlewares.Middleware)

	longgin.RegisterJsonController(publicGroup.Group("/session_data"), &sessionDataController.SessionDataController{})
	longgin.RegisterJsonController(publicGroup.Group("/user"), &userController.UserController{})
	longgin.RegisterJsonController(publicGroup.Group("/settings"), &settings.SettingsController{})
	longgin.RegisterJsonController(publicGroup.Group("/user/demo"), &userController.DemoController{})
	longgin.RegisterJsonController(publicGroup.Group("/yangfen"), &yangfen.YangfenController{})
	longgin.RegisterJsonController(publicGroup.Group("/index"), &index.IndexController{})
	longgin.RegisterJsonController(publicGroup.Group("/long_store"), &longStoreController.LongStoreController{})
	longgin.RegisterJsonController(publicGroup.Group("/ppz"), &ppzController.PpzController{})
	longgin.RegisterJsonController(publicGroup.Group("/ppz/ppz_map"), &ppzController.PpzMapController{})
	longgin.RegisterJsonController(publicGroup.Group("/gaode"), &gaodeController.GaodeController{})
	longgin.RegisterJsonController(publicGroup.Group("/long_doc"), &longDocController.LongDocController{})
	longgin.RegisterJsonController(publicGroup.Group("/long_chat/chat"), &longChatController.ChatController{})
	longgin.RegisterJsonController(publicGroup.Group("/long_chat/message"), &longChatController.MessageController{})
	longgin.RegisterJsonController(publicGroup.Group("/long_chat/friend"), &longChatController.FriendController{})
	longgin.RegisterJsonController(publicGroup.Group("/long_chat/member"), &longChatController.MemberController{})
	longgin.RegisterJsonController(publicGroup.Group("/long_cli"), &longCliController.LongCliController{})
	longgin.RegisterJsonController(publicGroup.Group("/feishu_config"), &feishuController.FeishuConfigController{})
	longgin.RegisterJsonController(publicGroup.Group("/feishu_bitable_config"), &feishuController.FeishuBitableConfigController{})
	// longgin.RegisterJsonController(publicGroup.Group("/feishu"), &feishuController.FeishuController{})
	longgin.RegisterJsonController(publicGroup.Group("/remote_table"), &feishuController.FeishuController{})
	longgin.RegisterJsonController(publicGroup.Group("/github_config"), &githubController.GithubConfigController{})
	longgin.RegisterJsonController(publicGroup.Group("/github"), &githubController.GithubController{})
	longgin.RegisterJsonController(publicGroup.Group("/long_work"), &longWorkController.WorkController{})

	// ==================== 无需登录 ====================
	authGroup := engine.Group("/auth")
	longgin.RegisterJsonController(authGroup, &userController.AuthController{})

	apiCatcherRoot := engine.Group("/api_catcher")
	longgin.RegisterJsonController(apiCatcherRoot, &apiCatcherController.ApiCatcherController{})

	// ↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑ 后端接口 ↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑

}
