package desktop

import (
	"time"

	"github.com/armylong/go-library/service/sqlite"
	userModel "github.com/armylong/armylong-go/internal/model/user"
)

type TbApp struct {
	AppId      int64     `json:"app_id" db:"pk"`
	AppName    string    `json:"app_name"`
	Desc       string    `json:"desc"`
	Icon       string    `json:"icon"`
	Url        string    `json:"url"`
	Type       int       `json:"type"`
	Permission int       `json:"permission"`
	Status     int       `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type tbAppModel struct{}

var TbAppModel = &tbAppModel{}

func init() {
	_ = TbAppModel.CreateTable()
	_ = TbAppModel.InitDefaultApps()
}

func (m *tbAppModel) TableName() string {
	return "tb_app"
}

func (m *tbAppModel) CreateTable() error {
	sql := `
	CREATE TABLE IF NOT EXISTS tb_app (
		app_id INTEGER PRIMARY KEY AUTOINCREMENT,
		app_name TEXT NOT NULL UNIQUE,
		desc TEXT,
		icon TEXT,
		url TEXT,
		type INTEGER DEFAULT 1,
		permission INTEGER DEFAULT 0,
		status INTEGER DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := sqlite.DB.DB().Exec(sql)
	return err
}

func defaultApps() []*TbApp {
	return []*TbApp{
		{AppName: "gomoku", Desc: "经典黑白对弈，五子连珠获胜", Icon: "⚫", Url: "gomoku/index.html", Type: AppTypeGame, Permission: userModel.UserPermissionNormal, Status: 1},
		{AppName: "chinese-chess", Desc: "楚河汉界，红黑对弈", Icon: "♔", Url: "chinese-chess/index.html", Type: AppTypeGame, Permission: userModel.UserPermissionNormal, Status: 1},
		{AppName: "go", Desc: "黑白之道，纵横十九路", Icon: "◯", Url: "go/index.html", Type: AppTypeGame, Permission: userModel.UserPermissionNormal, Status: 1},
		{AppName: "doudizhu", Desc: "经典扑克游戏，叫地主、炸牌、火箭", Icon: "🃏", Url: "doudizhu/index.html", Type: AppTypeGame, Permission: userModel.UserPermissionNormal, Status: 1},
		{AppName: "gouji", Desc: "山东特色扑克，6人3对3团队对抗", Icon: "🎴", Url: "gouji/index.html", Type: AppTypeGame, Permission: userModel.UserPermissionNormal, Status: 1},
		{AppName: "baohuang", Desc: "山东特色扑克，皇帝+保皇派 vs 平民", Icon: "👑", Url: "baohuang/index.html", Type: AppTypeGame, Permission: userModel.UserPermissionNormal, Status: 1},
		{AppName: "snake", Desc: "经典小游戏，控制蛇吃食物不断成长", Icon: "🐍", Url: "snake/index.html", Type: AppTypeGame, Permission: userModel.UserPermissionNormal, Status: 1},
		{AppName: "tetris", Desc: "经典益智游戏，旋转消除方块得分", Icon: "🧱", Url: "tetris/index.html", Type: AppTypeGame, Permission: userModel.UserPermissionNormal, Status: 1},
		{AppName: "yangfen", Desc: "氧分充值、消费、转账、查询", Icon: "💨", Url: "yangfen/index.html", Type: AppTypeApplication, Permission: userModel.UserPermissionNormal, Status: 1},
		{AppName: "user-management", Desc: "用户列表、封禁解封、踢下线、密码管理、管理员设置", Icon: "👥", Url: "user-management/index.html", Type: AppTypeApplication, Permission: userModel.UserPermissionAdmin, Status: 1},
		{AppName: "sqlite-manager", Desc: "数据库表结构查看、数据浏览", Icon: "🗃️", Url: "sqlite-manager/index.html", Type: AppTypeApplication, Permission: userModel.UserPermissionSuperAdmin, Status: 1},
		{AppName: "api-catcher", Desc: "接口抓取管理，实时监控接口数据", Icon: "📡", Url: "api-catcher/index.html", Type: AppTypeApplication, Permission: userModel.UserPermissionSuperAdmin, Status: 1},
	}
}

func (m *tbAppModel) InitDefaultApps() error {
	for _, app := range defaultApps() {
		existing, err := m.GetByAppName(app.AppName)
		if err != nil || existing == nil {
			_, _ = m.Create(app)
		} else {
			if existing.Permission != app.Permission {
				existing.Permission = app.Permission
				_ = m.Update(existing)
			}
		}
	}
	return nil
}

func (m *tbAppModel) Create(app *TbApp) (int64, error) {
	app.CreatedAt = time.Now()
	app.UpdatedAt = time.Now()
	return sqlite.DB.Insert(m.TableName(), app)
}

func (m *tbAppModel) GetByAppId(appId int64) (*TbApp, error) {
	var app TbApp
	app.AppId = appId
	err := sqlite.DB.GetByPkId(m.TableName(), &app)
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (m *tbAppModel) GetByAppName(appName string) (*TbApp, error) {
	var app TbApp
	err := sqlite.DB.FindOne(m.TableName(), &app, "app_name = ?", appName)
	if err != nil {
		return nil, err
	}
	return &app, nil
}

// ListByPermission 根据用户权限查询可见应用
// 用户权限: 0=普通用户, 1=超管, 2=管理员
// 应用权限: 0=所有人可见, 1=仅超管可见, 2=管理员和超管可见
func (m *tbAppModel) ListByPermission(userPermission int) ([]*TbApp, error) {
	var apps []*TbApp
	var err error

	switch userPermission {
	case userModel.UserPermissionSuperAdmin:
		err = sqlite.DB.Find(m.TableName(), &apps, "status = 1 ORDER BY type, app_id")
	case userModel.UserPermissionAdmin:
		err = sqlite.DB.Find(m.TableName(), &apps, "status = 1 AND (permission = 0 OR permission = 2) ORDER BY type, app_id")
	default:
		err = sqlite.DB.Find(m.TableName(), &apps, "status = 1 AND permission = 0 ORDER BY type, app_id")
	}

	return apps, err
}

func (m *tbAppModel) Update(app *TbApp) error {
	app.UpdatedAt = time.Now()
	return sqlite.DB.UpdateByPkId(m.TableName(), app)
}

func (m *tbAppModel) Delete(appId int64) error {
	app := &TbApp{AppId: appId}
	return sqlite.DB.DeleteByPkId(m.TableName(), app)
}
