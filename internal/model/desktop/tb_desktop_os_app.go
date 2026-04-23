package desktop

import (
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

type TbDesktopOsApp struct {
	Id        int64     `json:"id" db:"pk"`
	AppName   string    `json:"app_name"`
	Label     string    `json:"label"`
	Desc      string    `json:"desc"`
	Icon      string    `json:"icon"`
	Url       string    `json:"url"`
	Type      int       `json:"type"`
	Status    int       `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type tbDesktopOsAppModel struct{}

var TbDesktopOsAppModel = &tbDesktopOsAppModel{}

func init() {
	_ = TbDesktopOsAppModel.CreateTable()
	_ = TbDesktopOsAppModel.InitDefaultApps()
}

func (m *tbDesktopOsAppModel) TableName() string {
	return "tb_desktop_os_app"
}

func (m *tbDesktopOsAppModel) CreateTable() error {
	sql := `
	CREATE TABLE IF NOT EXISTS tb_desktop_os_app (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		app_name TEXT NOT NULL UNIQUE,
		label TEXT NOT NULL,
		desc TEXT,
		icon TEXT,
		url TEXT,
		type INTEGER DEFAULT 1,
		status INTEGER DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := sqlite.DB.DB().Exec(sql)
	return err
}

func (m *tbDesktopOsAppModel) InitDefaultApps() error {
	defaultApps := []*TbDesktopOsApp{
		{AppName: "gomoku", Label: "五子棋", Desc: "经典黑白对弈，五子连珠获胜", Icon: "⚫", Url: "gomoku/index.html", Type: 1, Status: 1},
		{AppName: "chinese-chess", Label: "中国象棋", Desc: "楚河汉界，红黑对弈", Icon: "♔", Url: "chinese-chess/index.html", Type: 1, Status: 1},
		{AppName: "go", Label: "围棋", Desc: "黑白之道，纵横十九路", Icon: "◯", Url: "go/index.html", Type: 1, Status: 1},
		{AppName: "doudizhu", Label: "斗地主", Desc: "经典扑克游戏，叫地主、炸牌、火箭", Icon: "🃏", Url: "doudizhu/index.html", Type: 1, Status: 1},
		{AppName: "gouji", Label: "够级", Desc: "山东特色扑克，6人3对3团队对抗", Icon: "🎴", Url: "gouji/index.html", Type: 1, Status: 1},
		{AppName: "baohuang", Label: "保皇", Desc: "山东特色扑克，皇帝+保皇派 vs 平民", Icon: "👑", Url: "baohuang/index.html", Type: 1, Status: 1},
		{AppName: "snake", Label: "贪吃蛇", Desc: "经典小游戏，控制蛇吃食物不断成长", Icon: "🐍", Url: "snake/index.html", Type: 1, Status: 1},
		{AppName: "tetris", Label: "俄罗斯方块", Desc: "经典益智游戏，旋转消除方块得分", Icon: "🧱", Url: "tetris/index.html", Type: 1, Status: 1},
		{AppName: "yangfen", Label: "氧分管理", Desc: "氧分充值、消费、转账、查询", Icon: "💨", Url: "yangfen/index.html", Type: 1, Status: 1},
		{AppName: "user-management", Label: "用户管理", Desc: "用户列表、封禁解封、踢下线、密码管理、管理员设置", Icon: "👥", Url: "user-management/index.html", Type: 1, Status: 1},
		{AppName: "sqlite-manager", Label: "SQLite管理", Desc: "数据库表结构查看、数据浏览", Icon: "🗃️", Url: "sqlite-manager/index.html", Type: 1, Status: 1},
		{AppName: "api-catcher", Label: "API Catcher", Desc: "接口抓取管理，实时监控接口数据", Icon: "📡", Url: "api-catcher/index.html", Type: 1, Status: 1},
	}

	for _, app := range defaultApps {
		existing, err := m.GetByAppName(app.AppName)
		if err != nil || existing == nil {
			_, _ = m.Create(app)
		}
	}
	return nil
}

func (m *tbDesktopOsAppModel) Create(app *TbDesktopOsApp) (int64, error) {
	app.CreatedAt = time.Now()
	app.UpdatedAt = time.Now()
	return sqlite.DB.Insert(m.TableName(), app)
}

func (m *tbDesktopOsAppModel) GetById(id int64) (*TbDesktopOsApp, error) {
	var app TbDesktopOsApp
	app.Id = id
	err := sqlite.DB.GetByPkId(m.TableName(), &app)
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (m *tbDesktopOsAppModel) GetByAppName(appName string) (*TbDesktopOsApp, error) {
	var app TbDesktopOsApp
	err := sqlite.DB.FindOne(m.TableName(), &app, "app_name = ?", appName)
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (m *tbDesktopOsAppModel) ListAll() ([]*TbDesktopOsApp, error) {
	var apps []*TbDesktopOsApp
	err := sqlite.DB.Find(m.TableName(), &apps, "1=1 ORDER BY type, id")
	return apps, err
}

func (m *tbDesktopOsAppModel) ListActive() ([]*TbDesktopOsApp, error) {
	var apps []*TbDesktopOsApp
	err := sqlite.DB.Find(m.TableName(), &apps, "status = 1 ORDER BY type, id")
	return apps, err
}

func (m *tbDesktopOsAppModel) Update(app *TbDesktopOsApp) error {
	app.UpdatedAt = time.Now()
	return sqlite.DB.UpdateByPkId(m.TableName(), app)
}

func (m *tbDesktopOsAppModel) Delete(id int64) error {
	app := &TbDesktopOsApp{Id: id}
	return sqlite.DB.DeleteByPkId(m.TableName(), app)
}
