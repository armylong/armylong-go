# 从日志查找 Trae 的 session_id 流程

## 一、背景

Trae CN 的 session_id 是一个复合字符串，格式为：

```
.{userId}:{traceId}_{chatSessionId}.{userMessageId}.{aiMessageId}:Trae CN.T({timestamp})
```

示例：
```
.3563990877237419:8d94493fc19b76d3aa608a750c3b5526_6a27ed0e3882798f1b1c4d3e.6a3bcd5d4d29cf7835f82296.6a3bcd5d87846c5253a6faff:Trae CN.T(2026/6/24 20:28:13)
```

需要 5 个 ID + 1 个时间戳才能拼出完整 session_id。

## 二、数据目录（跨系统）

| 系统 | 路径 |
|------|------|
| macOS | `~/Library/Application Support/Trae CN` |
| Windows | `%APPDATA%\Trae CN` |
| Linux | `~/.config/Trae CN` |

## 三、日志目录结构

```
{数据目录}/logs/
├── 20260624T154634/          ← 日志目录，格式 {日期}T{时间}
│   ├── Modular/
│   │   └── ai-agent_0_1782303910319_stdout.log   ← 核心：AI Agent 日志
│   ├── window2/
│   │   └── renderer.log
│   └── ...
├── 20260624T202510/
└── ...
```

## 四、获取 session_id 的步骤

### 步骤 1：找日志目录

- 路径：`{数据目录}/logs/*T*`
- 按修改时间倒序排列，优先搜索最新的
- 可选：用 `--time` 参数过滤，只搜指定日期的目录

### 步骤 2：找 AI Agent 日志文件

- 在每个日志目录下的 `Modular/` 子目录中
- 文件名格式：`ai-agent_*_stdout.log`

### 步骤 3：匹配提问，提取关键 ID

在日志中搜索包含以下条件的行：
- 包含提问关键词（取前 30 字符做初步匹配）
- 包含 `create_agent_task`
- 包含 `raw_input` 或 `input`

匹配到后，用正则提取：

| 正则 | 提取字段 | 含义 |
|------|---------|------|
| `trace_id="(\w+)"` | trace_id | 请求追踪 ID |
| `session_id=(\w+)` | chat_session_id | 会话 ID |
| `task_id=(\w+)` | task_id | 任务 ID |
| `message_id=(\w+)` | user_message_id | 用户消息 ID |
| `(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2})` | timestamp | 时间戳 |

还需要从日志内容中提取：

| 字段 | 来源 |
|------|------|
| userId | 日志行中的 `unique_user_id` 字段 |

二次验证：对 `raw_input` 做转义还原后，确认提问内容完整匹配。

### 步骤 4：找 ai_message_id

在同一日志文件中搜索：
- 包含 `ChatService` 和 `create message`
- 匹配同一 `chat_session_id` + `trace_id`

日志行格式：
```
[ChatService] create message, chat_session_id: {sid}, message_id: {mid} trace_id="{tid}"
```

提取 `message_id` 即为 `ai_message_id`。

### 步骤 5：拼接完整 session_id

```
.{userId}:{traceId}_{chatSessionId}.{userMessageId}.{aiMessageId}:Trae CN.T({timestamp})
```

timestamp 格式转换：`2026-06-24T20:28:13` → `2026/6/24 20:28:13`

## 五、脚本设计

### 命令行参数

```
python3 find_session_id.py <提问内容> [--time YYYY-MM-DD]
```

| 参数 | 必选 | 说明 |
|------|------|------|
| 提问内容 | 是 | 要查找的提问文本 |
| --time | 否 | 指定日期，只搜对应日志目录，加速查询 |

### 输出格式

找到时输出完整 session_id，支持多条结果：

```
✅ 找到 2 个匹配结果

--- 结果 #1 ---
提问: 你叫什么名字
时间: 2026-06-24 20:28:13
trace_id: 8d94493fc19b76d3aa608a750c3b5526
session_id: .3563990877237419:8d94493fc19b76d3aa608a750c3b5526_6a27ed0e3882798f1b1c4d3e.6a3bcd5d4d29cf7835f82296.6a3bcd5d87846c5253a6faff:Trae CN.T(2026/6/24 20:28:13)
```

### 异常处理

- 日志目录不存在：提示未找到 Trae 数据目录
- 无匹配结果：提示未找到匹配的提问
- ai_message_id 找不到：输出不完整的 session_id 并标注警告
