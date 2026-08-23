package long_work

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

// 任务数据（JSON数组，可直接展示为表格）
type TaskDataItem struct {
	RecordId string `json:"record_id"`
	json.RawMessage
}

func (i TaskDataItem) MarshalJSON() ([]byte, error) {
	if len(i.RawMessage) == 0 {
		return []byte("null"), nil
	}

	rid, _ := json.Marshal(i.RecordId)

	dec := json.NewDecoder(bytes.NewReader(i.RawMessage))
	tok, err := dec.Token()
	if err != nil || tok != json.Delim('{') {
		return i.RawMessage, nil
	}

	var buf bytes.Buffer
	buf.WriteByte('{')
	buf.WriteString(`"record_id":`)
	buf.Write(rid)

	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		key := tok.(string)
		var val json.RawMessage
		dec.Decode(&val)

		if key == "record_id" {
			continue
		}

		buf.WriteByte(',')
		k, _ := json.Marshal(key)
		buf.Write(k)
		buf.WriteByte(':')
		buf.Write(val)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

func (i *TaskDataItem) UnmarshalJSON(data []byte) error {
	i.RawMessage = data
	var m map[string]json.RawMessage
	if err := json.Unmarshal(data, &m); err == nil {
		if rid, ok := m["record_id"]; ok {
			json.Unmarshal(rid, &i.RecordId)
		}
	}
	return nil
}

type TaskData []TaskDataItem

func (d *TaskData) Value() (driver.Value, error) {
	if d == nil {
		return nil, nil // 空任务 data 为 nil，数据库存 NULL
	}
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
type TbLongWorkTask struct {
	TaskId      int64        `json:"task_id" db:"pk"` // 任务id，自增主键
	Uid         int64        `json:"uid"`             // 用户uid
	WorkId      int64        `json:"work_id"`         // 工作id
	LocalPath   string       `json:"local_path"`      // 任务对应的本地资源目录
	DataHash    string       `json:"data_hash"`       // 任务数据MD5，防重复提交
	Data        *TaskData    `json:"data"`            // 任务数据
	RemoteTable *RemoteTable `json:"remote_table"`    // 远程表格(快照, 防止后期变更表格后, 任务修改还是得提交到原表格内)
	AuditReason string       `json:"audit_reason"`    // 审核结果理由
	RejectCount int          `json:"reject_count"`    // 驳回次数
	Status      int          `json:"status"`          // 任务状态: 0新创建 1用户提交 2系统提交 3审核通过 4审核驳回 5废弃
	SubmittedAt time.Time    `json:"submitted_at"`    // 提交时间
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

type tbLongWorkTaskModel struct{}

var TbLongWorkTaskModel = &tbLongWorkTaskModel{}

func init() {
	_ = TbLongWorkTaskModel.CreateTable()
}

func (m *tbLongWorkTaskModel) TableName() string {
	return "tb_long_work_task"
}

// 建表
func (m *tbLongWorkTaskModel) CreateTable() error {
	sql := `
	CREATE TABLE IF NOT EXISTS tb_long_work_task (
		task_id INTEGER PRIMARY KEY AUTOINCREMENT,
		uid INTEGER NOT NULL,
		work_id INTEGER NOT NULL,
		local_path TEXT NOT NULL DEFAULT '',
		data_hash TEXT NOT NULL DEFAULT '',
		data TEXT,
		remote_table TEXT,
		audit_reason TEXT NOT NULL DEFAULT '',
		reject_count INTEGER NOT NULL DEFAULT 0,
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
	return sqlite.DB.AutoMigrate(m.TableName(), &TbLongWorkTask{})
}

// 新增
func (m *tbLongWorkTaskModel) Create(ctx context.Context, task *TbLongWorkTask) (int64, error) {
	return sqlite.DB.Insert(m.TableName(), task)
}

// 按主键更新
func (m *tbLongWorkTaskModel) UpdateByPkId(ctx context.Context, task *TbLongWorkTask, cols ...string) error {
	return sqlite.DB.UpdateByPkId(m.TableName(), task, cols...)
}

// 按taskId查询
func (m *tbLongWorkTaskModel) GetByTaskId(ctx context.Context, taskId int64) (*TbLongWorkTask, error) {
	var task TbLongWorkTask
	task.TaskId = taskId
	err := sqlite.DB.GetByPkId(m.TableName(), &task)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // 不存在
		}
		return nil, err
	}
	return &task, nil
}

// 按taskId删除
func (m *tbLongWorkTaskModel) DeleteByTaskId(ctx context.Context, taskId int64) error {
	return sqlite.DB.DeleteByPkId(m.TableName(), &TbLongWorkTask{TaskId: taskId})
}

// 按uid+task_id查询
func (m *tbLongWorkTaskModel) GetByUidAndTaskId(ctx context.Context, uid int64, taskId int64) (*TbLongWorkTask, error) {
	var task TbLongWorkTask
	err := sqlite.DB.FindOne(m.TableName(), &task, "uid = ? AND task_id = ?", uid, taskId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // 不存在
		}
		return nil, err
	}
	return &task, nil
}

// 按uid+work_id+task_id查询
func (m *tbLongWorkTaskModel) GetByUidAndWorkIdAndTaskId(ctx context.Context, uid, workId int64, taskId int64) (*TbLongWorkTask, error) {
	var task TbLongWorkTask
	err := sqlite.DB.FindOne(m.TableName(), &task, "uid = ? AND work_id = ? AND task_id = ?", uid, workId, taskId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // 不存在
		}
		return nil, err
	}
	return &task, nil
}

// 按uid+work_id+task_id删除
func (m *tbLongWorkTaskModel) DeleteByUidAndWorkIdAndTaskId(ctx context.Context, uid, workId int64, taskId int64) error {
	return sqlite.DB.DeleteByWhere(m.TableName(), "uid = ? AND work_id = ? AND task_id = ?", uid, workId, taskId)
}

// 更新
func (m *tbLongWorkTaskModel) Update(ctx context.Context, task *TbLongWorkTask) error {
	task.UpdatedAt = time.Now()
	return sqlite.DB.UpdateByPkId(m.TableName(), task)
}

// 按uid和workId查询任务列表
func (m *tbLongWorkTaskModel) ListByUidAndWorkId(ctx context.Context, uid, workId int64) ([]*TbLongWorkTask, error) {
	var tasks []*TbLongWorkTask
	err := sqlite.DB.Find(m.TableName(), &tasks, "uid = ? AND work_id = ? ORDER BY task_id DESC", uid, workId)
	return tasks, err
}

// 按workId查询任务列表
func (m *tbLongWorkTaskModel) ListByWorkId(ctx context.Context, workId int64) ([]*TbLongWorkTask, error) {
	var tasks []*TbLongWorkTask
	err := sqlite.DB.Find(m.TableName(), &tasks, "work_id = ? ORDER BY task_id DESC", workId)
	return tasks, err
}

// 按dataHash查询（防重复提交）
func (m *tbLongWorkTaskModel) GetByDataHash(ctx context.Context, uid, workId int64, dataHash string) (*TbLongWorkTask, error) {
	var task TbLongWorkTask
	err := sqlite.DB.FindOne(m.TableName(), &task, "uid = ? AND work_id = ? AND data_hash = ?", uid, workId, dataHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // 不存在
		}
		return nil, err
	}
	return &task, nil
}

// 按workId查询今日总提交数量
func (m *tbLongWorkTaskModel) CountTodayByWorkId(ctx context.Context, workId int64) (int64, error) {
	return sqlite.DB.Count(m.TableName(), "status > ? AND work_id = ? AND date(created_at) = date('now')", TaskStatusNew, workId)
}

// 按uid和workId查询每日完成数（按日期分组）
func (m *tbLongWorkTaskModel) CountDailyByUidAndWorkId(ctx context.Context, uid, workId int64) (map[string]int, error) {
	rows, err := sqlite.DB.DB().Query(
		"SELECT date(created_at) as day, COUNT(*) as count FROM tb_long_work_task WHERE uid = ? AND work_id = ? GROUP BY date(created_at)",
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
func (m *tbLongWorkTaskModel) CountByUidAndWorkId(ctx context.Context, uid, workId int64) (int64, error) {
	return sqlite.DB.Count(m.TableName(), "uid = ? AND work_id = ?", uid, workId)
}

// 按任务id列表批量查询
func (m *tbLongWorkTaskModel) ListByTaskIds(ctx context.Context, taskIds []int64) ([]*TbLongWorkTask, error) {
	if len(taskIds) == 0 {
		return nil, nil
	}
	pkIds := make([]any, len(taskIds))
	for i, id := range taskIds {
		pkIds[i] = id
	}
	var tasks []*TbLongWorkTask
	if err := sqlite.DB.GetByPkIds(m.TableName(), &tasks, pkIds); err != nil {
		return nil, err
	}
	return tasks, nil
}

// 按条件查询总完成数
func (m *tbLongWorkTaskModel) CountByWhere(ctx context.Context, where string, args ...any) (int64, error) {
	return sqlite.DB.Count(m.TableName(), where, args...)
}

// 按uid查询今日提交数量
func (m *tbLongWorkTaskModel) CountTodayByUid(ctx context.Context, workId, uid int64, status []int) (int64, error) {
	today := time.Now().Format("2006-01-02")
	return m.CountTask(ctx, workId, uid, status, today, today)
}

// 按uid+workId+多个状态查询条数，可选时间范围
// status: 要查的状态列表；startTime/endTime: 空字符串表示不限
func (m *tbLongWorkTaskModel) CountTask(ctx context.Context, workId, uid int64, status []int, startTime, endTime string) (int64, error) {
	if workId == 0 {
		return 0, nil
	}

	args := []any{workId}
	where := "work_id = ?"
	if uid > 0 {
		where = "uid = ? AND " + where
		args = append([]any{uid}, args...)
	}
	if len(status) > 0 {
		placeholders := make([]string, len(status))
		for i, s := range status {
			placeholders[i] = "?"
			args = append(args, s)
		}
		where += fmt.Sprintf(" AND status IN (%s)", strings.Join(placeholders, ","))
	}
	if startTime != "" {
		where += " AND date(created_at) >= ?"
		args = append(args, startTime)
	}
	if endTime != "" {
		where += " AND date(created_at) <= ?"
		args = append(args, endTime)
	}
	return sqlite.DB.Count(m.TableName(), where, args...)
}

func (m *tbLongWorkTaskModel) ListTask(ctx context.Context, workId, uid int64, status []int, startTime, endTime string) ([]*TbLongWorkTask, error) {
	if workId == 0 {
		return nil, nil
	}

	args := []any{workId}
	where := "work_id = ?"
	if uid > 0 {
		where = "uid = ? AND " + where
		args = append([]any{uid}, args...)
	}
	if len(status) > 0 {
		placeholders := make([]string, len(status))
		for i, s := range status {
			placeholders[i] = "?"
			args = append(args, s)
		}
		where += fmt.Sprintf(" AND status IN (%s)", strings.Join(placeholders, ","))
	}
	if startTime != "" {
		where += " AND date(created_at) >= ?"
		args = append(args, startTime)
	}
	if endTime != "" {
		where += " AND date(created_at) <= ?"
		args = append(args, endTime)
	}

	var tasks []*TbLongWorkTask
	err := sqlite.DB.Find(m.TableName(), &tasks, where, args...)
	return tasks, err
}
