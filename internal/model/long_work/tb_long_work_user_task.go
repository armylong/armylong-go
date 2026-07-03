package long_work

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

// 任务数据（JSON数组，可直接展示为表格）
type TaskData []map[string]interface{}

func (d TaskData) Value() (driver.Value, error) {
	return json.Marshal(d)
}

func (d *TaskData) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("cannot scan %T into TaskData", value)
	}
	return json.Unmarshal(bytes, d)
}

// 用户工作任务
type TbLongWorkUserTask struct {
	TaskId           int64      `json:"task_id" db:"pk"`   // 任务id，自增主键
	Uid              int64      `json:"uid"`               // 用户uid
	WorkId           int64      `json:"work_id"`           // 工作id
	FeishuRecordId   string     `json:"feishu_record_id"`  // 飞书记录id，非空=已提交飞书
	DataHash         string     `json:"data_hash"`         // 任务数据MD5，防重复提交
	Data             *TaskData  `json:"data"`              // 任务数据
	SettlementAmount string     `json:"settlement_amount"` // 结算金额
	Status           int        `json:"status"`            // 任务状态: 0已审核 1返修 2完结
	SubmittedAt      *time.Time `json:"submitted_at"`      // 提交时间
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type tbLongWorkUserTaskModel struct{}

var TbLongWorkUserTaskModel = &tbLongWorkUserTaskModel{}

func init() {
	_ = TbLongWorkUserTaskModel.CreateTable()
}

func (m *tbLongWorkUserTaskModel) TableName() string {
	return "tb_long_work_user_task"
}

// 建表
func (m *tbLongWorkUserTaskModel) CreateTable() error {
	sql := `
	CREATE TABLE IF NOT EXISTS tb_long_work_user_task (
		task_id INTEGER PRIMARY KEY AUTOINCREMENT,
		uid INTEGER NOT NULL,
		work_id INTEGER NOT NULL,
		feishu_record_id TEXT NOT NULL DEFAULT '',
		data_hash TEXT NOT NULL DEFAULT '',
		data TEXT,
		settlement_amount TEXT NOT NULL DEFAULT '0.00',
		status INTEGER NOT NULL DEFAULT 0,
		submitted_at DATETIME,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := sqlite.DB.DB().Exec(sql)
	if err != nil {
		return err
	}
	return sqlite.DB.AutoMigrate(m.TableName(), &TbLongWorkUserTask{})
}

// 新增
func (m *tbLongWorkUserTaskModel) Create(ctx context.Context, task *TbLongWorkUserTask) (int64, error) {
	return sqlite.DB.Insert(m.TableName(), task)
}

// 按taskId查询
func (m *tbLongWorkUserTaskModel) GetByTaskId(ctx context.Context, taskId int64) (*TbLongWorkUserTask, error) {
	var task TbLongWorkUserTask
	task.TaskId = taskId
	err := sqlite.DB.GetByPkId(m.TableName(), &task)
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// 更新
func (m *tbLongWorkUserTaskModel) Update(ctx context.Context, task *TbLongWorkUserTask) error {
	task.UpdatedAt = time.Now()
	return sqlite.DB.UpdateByPkId(m.TableName(), task)
}

// 按uid和workId查询任务列表
func (m *tbLongWorkUserTaskModel) ListByUidAndWorkId(ctx context.Context, uid, workId int64) ([]*TbLongWorkUserTask, error) {
	var tasks []*TbLongWorkUserTask
	err := sqlite.DB.Find(m.TableName(), &tasks, "uid = ? AND work_id = ? ORDER BY task_id DESC", uid, workId)
	return tasks, err
}

// 按workId查询任务列表
func (m *tbLongWorkUserTaskModel) ListByWorkId(ctx context.Context, workId int64) ([]*TbLongWorkUserTask, error) {
	var tasks []*TbLongWorkUserTask
	err := sqlite.DB.Find(m.TableName(), &tasks, "work_id = ? ORDER BY task_id DESC", workId)
	return tasks, err
}

// 按dataHash查询（防重复提交）
func (m *tbLongWorkUserTaskModel) GetByDataHash(ctx context.Context, uid, workId int64, dataHash string) (*TbLongWorkUserTask, error) {
	var task TbLongWorkUserTask
	err := sqlite.DB.FindOne(m.TableName(), &task, "uid = ? AND work_id = ? AND data_hash = ?", uid, workId, dataHash)
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// 按uid查询今日提交数量
func (m *tbLongWorkUserTaskModel) CountTodayByUid(ctx context.Context, uid int64, workId int64) (int64, error) {
	return sqlite.DB.Count(m.TableName(), "uid = ? AND work_id = ? AND date(created_at) = date('now')", uid, workId)
}

// 按workId查询今日总提交数量
func (m *tbLongWorkUserTaskModel) CountTodayByWorkId(ctx context.Context, workId int64) (int64, error) {
	return sqlite.DB.Count(m.TableName(), "work_id = ? AND date(created_at) = date('now')", workId)
}

// 按uid和workId查询每日完成数（按日期分组）
func (m *tbLongWorkUserTaskModel) CountDailyByUidAndWorkId(ctx context.Context, uid, workId int64) (map[string]int, error) {
	rows, err := sqlite.DB.DB().Query(
		"SELECT date(created_at) as day, COUNT(*) as count FROM tb_long_work_user_task WHERE uid = ? AND work_id = ? GROUP BY date(created_at)",
		uid, workId,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]int)
	for rows.Next() {
		var day string
		var count int
		if err := rows.Scan(&day, &count); err != nil {
			return nil, err
		}
		result[day] = count
	}
	return result, nil
}

// 按uid和workId查询总完成数
func (m *tbLongWorkUserTaskModel) CountByUidAndWorkId(ctx context.Context, uid, workId int64) (int64, error) {
	return sqlite.DB.Count(m.TableName(), "uid = ? AND work_id = ?", uid, workId)
}

// 按任务id列表批量查询
func (m *tbLongWorkUserTaskModel) ListByTaskIds(ctx context.Context, taskIds []int64) ([]*TbLongWorkUserTask, error) {
	if len(taskIds) == 0 {
		return nil, nil
	}
	pkIds := make([]any, len(taskIds))
	for i, id := range taskIds {
		pkIds[i] = id
	}
	var tasks []*TbLongWorkUserTask
	if err := sqlite.DB.GetByPkIds(m.TableName(), &tasks, pkIds); err != nil {
		return nil, err
	}
	return tasks, nil
}
