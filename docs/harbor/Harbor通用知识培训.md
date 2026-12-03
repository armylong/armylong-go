# Harbor通用知识培训

## 1\. 环境准备



### 前置要求



|要求|说明|
|---|---|
|Python|3\.12 或更高版本|
|uv|Python 包管理器（推荐），安装：`curl -LsSf ``https://astral.sh/uv/install.sh`` | sh`|
|Docker<br>|需要运行中的 Docker 守护进程（本地执行必须）|
|操作系统|macOS / Linux（Windows 需 WSL2）|



### 安装 Harbor



方式一：通过 uv 全局安装（推荐）

```Bash
uv tool install harbor
```



方式二：从源码安装（开发模式）

```Bash
git clone https://github.com/harbor-framework/harbor.git
cd harbor
uv sync --all-extras --dev
```



### 验证安装



```Bash
harbor --version
harbor --help
```



---



## 2\. 核心概念：Task 的生命周期



```Plain Text
┌─────────────────────────────────────────────────────────┐
│                    Task 生命周期                          │
│                                                         │
│  1. 定义 Task                                           │
│     task.toml + instruction.md + environment/ + tests/   │
│                    ↓                                    │
│  2. 构建环境                                             │
│     Docker build environment/Dockerfile                  │
│                    ↓                                    │
│  3. Agent 执行                                           │
│     Agent 读取 instruction.md，在容器中执行任务            │
│                    ↓                                    │
│  4. Verifier 验证                                        │
│     运行 tests/test.sh，产出 reward 文件                  │
│                    ↓                                    │
│  5. 收集结果                                             │
│     读取 reward.txt 或 reward.json                       │
└─────────────────────────────────────────────────────────┘
```



---



## 3\. Task 目录结构详解



以 `hello-world` 为例：



```Plain Text
hello-world/
├── task.toml          ← 任务配置文件（必需）
├── instruction.md     ← 给 Agent 的自然语言指令（必需）
├── environment/
│   └── Dockerfile     ← 定义运行环境（必需）
├── tests/
│   ├── test.sh        ← 验证入口脚本（必需）
│   └── test_state.py  ← pytest 测试文件（可选）
└── solution/
    └── solve.sh       ← 参考答案（可选，Oracle Agent 使用）
```



### 3\.1 task\.toml —— 任务配置



```TOML
schema_version = "1.1"           # 配置文件版本

[task]                           # 包信息（用于发布到注册表）
name = "harbor/hello-world"      # 包名，格式：org/name
description = ""                 # 任务描述
authors = []                     # 作者列表
keywords = []                    # 关键词

[metadata]                       # 元数据（不影响运行，用于分类）
author_name = "Alex Shaw"
author_email = "alexgshaw64@gmail.com"
difficulty = "easy"              # 难度：easy / medium / hard
category = "programming"         # 分类
tags = ["trivial"]               # 标签

[verifier]                       # 验证器配置
timeout_sec = 600.0              # 验证超时时间（秒）

[agent]                          # Agent 配置
timeout_sec = 1200.0              # Agent 执行超时时间（秒）

[environment]                    # 环境配置
build_timeout_sec = 600.0        # Docker 构建超时
cpus = 1                         # CPU 核心数
memory_mb = 2048                 # 内存（MB）
storage_mb = 10240               # 磁盘空间（MB）
gpus = 0                         # GPU 数量
mcp_servers = []                 # MCP 服务器列表

[verifier.env]                   # 验证器环境变量（从宿主机解析）
[solution.env]                   # 参考答案环境变量
```



**关键字段速查：**



|字段|位置|默认值|说明|
|---|---|---|---|
|`timeout_sec`|`[verifier]`|600\.0|验证脚本最长运行时间|
|`timeout_sec`|`[agent]`|600\.0|Agent 最长执行时间|
|`build_timeout_sec`|`[environment]`|600\.0|Docker 构建最长等待时间|
|`cpus`|`[environment]`|None|CPU 核心数限制|
|`memory_mb`|`[environment]`|None|内存限制|
|`gpus`|`[environment]`|0|GPU 数量|
|`gpu_types`|`[environment]`|None|可接受的 GPU 型号列表|



### 3\.2 instruction\.md —— 给 Agent 的指令



```Markdown
Create a file called hello.txt with "Hello, world!" as the content.
```



**写好 instruction\.md 的原则：**

- 明确、无歧义：Agent 看到的只有这段文字

- 指定文件路径：告诉 Agent 输出文件放在哪里

- 指定格式要求：如需要特定格式，要明确说明

- 不要泄露测试细节：Agent 不应该知道 test\.sh 的内容

    

### 3\.3 environment/Dockerfile —— 运行环境



```Dockerfile
FROM ubuntu:24.04
WORKDIR /app
```



**要点：**

- `WORKDIR` 设置 Agent 的工作目录

- 只安装任务需要的依赖，不要安装测试依赖

- 不要把 `tests/` 或 `solution/` 复制到镜像中

    

### 3\.4 tests/test\.sh —— 验证入口



```Bash
#!/bin/bash

# 1. 安装测试依赖
apt-get update
apt-get install -y curl
curl -LsSf https://astral.sh/uv/0.9.7/install.sh | sh
source $HOME/.local/bin/env

# 2. 运行 pytest
uvx \
  --with pytest==8.4.1 \
  --with pytest-json-ctrf==0.3.5 \
  pytest --ctrf /logs/verifier/ctrf.json /tests/test_state.py -rA

# 3. 根据 pytest 结果写 reward
if [ $? -eq 0 ]; then
  echo 1 > /logs/verifier/reward.txt
else
  echo 0 > /logs/verifier/reward.txt
fi
```



**关键路径：**



|容器内路径|说明|
|---|---|
|`/app/`|Agent 的工作目录（WORKDIR）|
|`/tests/`|Harbor 自动上传 tests/ 目录到这里|
|`/logs/verifier/reward.txt`|**必须写！** 单值评分文件<br>|
|`/logs/verifier/reward.json`|多维度评分文件（可选）|
|`/logs/verifier/ctrf.json`|pytest 测试报告（可选，用于日志）|



### 3\.5 tests/test\_state\.py —— pytest 测试逻辑



```Python
from pathlib import Path

def test_hello_file_exists():
    hello_path = Path("/app/hello.txt")
    assert hello_path.exists(), f"File {hello_path} does not exist"

def test_hello_file_contents():
    hello_path = Path("/app/hello.txt")
    content = hello_path.read_text().strip()
    expected_content = "Hello, world!"
    assert content == expected_content, (
        f"File content is '{content}', expected '{expected_content}'"
    )
```



### 3\.6 solution/solve\.sh —— 参考答案



```Bash
#!/bin/bash
echo "Hello, world!" > hello.txt
echo "Done!"
```



**注意：** 参考答案只在 Oracle Agent 模式下使用，普通 Agent 看不到这个文件。



---



## 4\. 运行 hello\-world



### 方式一：指定本地任务路径



```Bash
harbor run -p examples/tasks/hello-world
```



### 方式二：使用 Oracle Agent（用参考答案验证任务本身是否正确）



```Bash
harbor run -p examples/tasks/hello-world --agent oracle
```



### 方式三：指定 Agent 和模型



```Bash
harbor run -p examples/tasks/hello-world --agent claude-code --model anthropic/claude-sonnet-4-6
```



### 常用运行参数



|参数|缩写|说明|
|---|---|---|
|`--path`|`-p`|本地任务目录路径|
|`--dataset`|`-d`|数据集名称（如 `terminal-bench@2.0`）|
|`--agent`|`-a`|Agent 名称（如 `claude-code`、`oracle`）|
|`--model`|`-m`|模型名称（如 `anthropic/claude-sonnet-4-6`）|
|`--n-concurrent`|`-n`|并发执行数|
|`--agent-env`|`--ae`|传递给 Agent 的环境变量|
|`--force-build`||强制重新构建 Docker 镜像|



---



## 5\. 运行结果解读



运行后，结果保存在 `jobs/` 或 `trials/` 目录下：



```Plain Text
trials/
└── <trial-id>/
    ├── result.json           ← Trial 结果（reward、异常信息等）
    ├── trial.log             ← Trial 运行日志
    ├── config.json           ← Trial 配置
    ├── agent/
    │   ├── trajectory.json   ← Agent 的完整操作轨迹
    │   └── claude-code.txt   ← Agent 的文本日志
    ├── verifier/
    │   ├── reward.json       ← 多维度评分
    │   ├── reward-details.json
    │   └── test-stdout.txt   ← 测试输出
    └── artifacts/
        └── manifest.json     ← 产物清单
```



**result\.json 关键字段：**



```JSON
{
  "verifier_result": {
    "rewards": {
      "reward": 1.0        // ← 核心评分！1.0 = 通过，0.0 = 不通过
    }
  },
  "exception_info": null,   // 如果有异常，这里会有信息
  "config": { ... }         // 运行配置
}
```



---



## 6\. 容器内的关键目录映射



```Plain Text
容器内路径                      来源/用途
─────────────────────────────────────────────────
/app/                          Agent 工作目录 (WORKDIR)
/tests/                        Harbor 自动上传 tests/ 目录
/tests/test.sh                 验证入口脚本
/tests/test_state.py           pytest 测试文件
/solution/                     ❌ Agent 看不到！只有 Oracle Agent 使用
/logs/verifier/reward.txt      验证器必须写入的评分文件
/logs/verifier/reward.json     多维度评分文件（可选）
/logs/agent/                   Agent 日志目录
```



---



## 7\. 快速初始化新任务



Harbor 提供了 `init` 命令快速创建任务骨架：



```Bash
# 交互式创建
harbor init

# 直接指定参数
harbor init -t my-org/my-first-task

# 不使用 pytest 模板（纯 bash 验证）
harbor init -t my-org/my-task --no-pytest

# 不包含参考答案
harbor init -t my-org/my-task --no-solution

# 创建多步骤任务
harbor init -t my-org/my-multi-step --steps 3
```



生成的骨架结构：



```Plain Text
my-first-task/
├── .gitignore
├── README.md
├── task.toml
├── instruction.md          ← 需要你填写
├── environment/
│   └── Dockerfile          ← 需要你修改
├── tests/
│   ├── test.sh             ← 需要你修改验证逻辑
│   └── test_outputs.py     ← 需要你填写 pytest 测试
└── solution/
    └── solve.sh            ← 需要你填写参考答案
```



---



## 8\. 常见问题排查



|问题|原因|解决方案|
|---|---|---|
|`Docker daemon not running`|Docker 未启动|启动 Docker Desktop|
|`reward file not found`|test\.sh 没写 reward|确保 test\.sh 写入 `/logs/verifier/reward.txt`|
|`verifier timeout`|验证超时|增大 `[verifier] timeout_sec`|
|`build timeout`|Docker 构建慢|增大 `[environment] build_timeout_sec`|
|`Agent failed to start`|API Key 未设置|用 `--ae ANTHROPIC_API_KEY=$KEY` 传递|

## 附录Harbor使用详细指引

### 1\) harbor如何设置国内模型环境变量

修改task\.toml中

\[verifier\.env\]

ANTHROPIC\_AUTH\_TOKEN="sk\-"

ANTHROPIC\_BASE\_URL="https://xxxxxx"

ANTHROPIC\_MODEL="gpt\-5\.6\-sol"

ANTHROPIC\_DEFAULT\_HAIKU\_MODEL="gpt\-5\.6\-sol"

ANTHROPIC\_DEFAULT\_SONNET\_MODEL="gpt\-5\.6\-sol"

ANTHROPIC\_DEFAULT\_OPUS\_MODEL="gpt\-5\.6\-sol"

CLAUDE\_CODE\_SUBAGENT\_MODEL="gpt\-5\.6\-sol"

### 2\) 实战Harbor工程怎么写？

实战：创建一个"排序任务"

**任务目标：** 让 Agent 读取一个包含数字的文件，排序后写入另一个文件。

#### 1\.1 初始化任务



```Bash
harbor init -t my-org/sort-numbers --no-pytest
```



这会生成骨架：

```Plain Text
sort-numbers/
├── .gitignore
├── README.md
├── task.toml
├── instruction.md
├── environment/
│   └── Dockerfile
├── tests/
│   └── test.sh
└── solution/
    └── solve.sh
```



#### 1\.2 编写 instruction\.md



```Markdown
There is a file at `/app/numbers.txt` containing one integer per line.

Read the file, sort the numbers in ascending order, and write the sorted
numbers to `/app/sorted.txt`. Each number should be on its own line.

Example:
If `/app/numbers.txt` contains:
5
2
8
1
Then `/app/sorted.txt` should contain:
1
2
5
8
```

**写 instruction\.md 的原则：**

1. **明确输入位置**：告诉 Agent 数据在哪里

2. **明确输出位置**：告诉 Agent 结果写到哪里

3. **给出示例**：用具体例子消除歧义

4. **不要泄露答案**：不要告诉 Agent 具体数字是什么

    

#### 1\.3 编写 environment/Dockerfile



```Dockerfile
FROM ubuntu:24.04

# 创建输入数据文件（在构建时写入，Agent 看不到 tests/ 和 solution/）
RUN echo -e "42\n17\n8\n95\n3\n61\n29\n54\n11\n76" > /app/numbers.txt

WORKDIR /app
```



**要点：**

- 数据文件在 Dockerfile 中创建，这样 Agent 运行时就能看到

- 不要把 tests/ 或 solution/ 复制到镜像中

    

#### 1\.4 编写 tests/test\.sh



```Bash
#!/bin/bash
set -e

EXPECTED="3
8
11
17
29
42
54
61
76
95"

ACTUAL=$(cat /app/sorted.txt 2>/dev/null || echo "")

if [ "$ACTUAL" = "$EXPECTED" ]; then
    echo 1 > /logs/verifier/reward.txt
else
    echo 0 > /logs/verifier/reward.txt
fi
```



**test\.sh 编写要点：**



|要点|说明|
|---|---|
|`set -e`|命令失败时立即退出|
|`2>/dev/null`|忽略错误输出|
|\`||
|写 reward|**必须**写入 `/logs/verifier/reward.txt`|
|退出码|test\.sh 的退出码不影响评分，只看 reward 文件|



#### 1\.5 编写 solution/solve\.sh



```Bash
#!/bin/bash
sort -n /app/numbers.txt > /app/sorted.txt
```



#### 1\.6 配置 task\.toml



```TOML
schema_version = "1.1"

[task]
name = "my-org/sort-numbers"
description = "Sort numbers from a file in ascending order"

[metadata]
difficulty = "easy"
category = "programming"
tags = ["sorting", "file-io"]

[verifier]
timeout_sec = 60.0

[agent]
timeout_sec = 120.0

[environment]
build_timeout_sec = 300.0
cpus = 1
memory_mb = 2048
storage_mb = 10240
gpus = 0
mcp_servers = []
```



#### 1\.7 运行测试

```Bash
# 先用 Oracle Agent 验证任务本身是否正确
harbor run -p sort-numbers --agent oracle

# 再用真实 Agent 测试
harbor run -p sort-numbers --agent claude-code --model anthropic/claude-sonnet-4-6
```



---



#### 2\. Verifier 工作原理详解



##### 2\.1 执行流程



```Plain Text
Agent 执行完成
     ↓
Harbor 上传 tests/ 目录到容器的 /tests/
     ↓
Harbor 在容器中执行 /tests/test.sh
     ↓
test.sh 运行验证逻辑
     ↓
test.sh 写入 /logs/verifier/reward.txt 或 reward.json
     ↓
Harbor 从容器下载 /logs/verifier/ 目录
     ↓
Harbor 读取 reward 文件，返回 VerifierResult
```



##### 2\.2 源码解析（verifier\.py 核心逻辑）



```Python
async def verify(self) -> VerifierResult:
    # 1. 上传 tests/ 到容器
    await self.environment.upload_dir(
        source_dir=tests_dir,
        target_dir="/tests/",
    )

    # 2. 合并环境变量
    merged_env = {
        **self.task.config.verifier.env,    # task.toml 中的 [verifier.env]
        **self.verifier_env,                 # 运行时传入的
        **self.override_env,                 # 覆盖的
    }

    # 3. 执行 test.sh
    await self.environment.exec(
        command=build_execution_command(test_script_path, ...),
        env=env,
    )

    # 4. 下载验证结果
    await self.environment.download_dir(
        source_dir="/logs/verifier/",
        target_dir=self.trial_paths.verifier_dir,
    )

    # 5. 解析 reward
    if reward_json_path.exists():
        rewards = self._parse_reward_json()    # 多维度
    elif reward_text_path.exists():
        rewards = self._parse_reward_text()    # 单值
    else:
        raise RewardFileNotFoundError(...)

    return VerifierResult(rewards=rewards)
```



##### 2\.3 reward\.txt 解析规则



```Python
def _parse_reward_text(self) -> dict[str, float | int]:
    # 读取文件内容，转为 float
    return {"reward": float(self.trial_paths.reward_text_path.read_text())}
```



- 文件内容必须是合法的数字（如 `1`、`0`、`0.85`）

- 空文件会报 `RewardFileEmptyError`

- 非数字内容会报 `VerifierOutputParseError`

    

##### 2\.4 reward\.json 解析规则



```Python
def _parse_reward_json(self) -> dict[str, float | int]:
    return json.loads(self.trial_paths.reward_json_path.read_text())
```



- JSON 对象，键值对形式

- 示例：`{"reward": 1.0}` 或 `{"correctness": 0.9, "quality": 0.8}`

    

---



#### 3\. test\.sh 编写模式大全



##### 3\.1 模式一：纯 bash 检查



```Bash
#!/bin/bash
set -e

if [ -f /app/output.txt ] && grep -q "expected_text" /app/output.txt; then
    echo 1 > /logs/verifier/reward.txt
else
    echo 0 > /logs/verifier/reward.txt
fi
```



**适用：** 简单的文件存在性检查、内容匹配



##### 3\.2 模式二：pytest 驱动



```Bash
#!/bin/bash

# 安装 uv 和 pytest
apt-get update && apt-get install -y curl
curl -LsSf https://astral.sh/uv/0.9.7/install.sh | sh
source $HOME/.local/bin/env

# 运行 pytest
uvx \
  --with pytest==8.4.1 \
  --with pytest-json-ctrf==0.3.5 \
  pytest --ctrf /logs/verifier/ctrf.json /tests/test_state.py -rA

if [ $? -eq 0 ]; then
    echo 1 > /logs/verifier/reward.txt
else
    echo 0 > /logs/verifier/reward.txt
fi
```



**适用：** 需要结构化断言、多个测试用例



##### 3\.3 模式三：多维度评分



```Bash
#!/bin/bash

CORRECTNESS=0
QUALITY=0

# 检查正确性
if grep -q "expected" /app/output.txt; then
    CORRECTNESS=1
fi

# 检查质量（如代码风格）
if grep -q "def " /app/output.txt && grep -q "return " /app/output.txt; then
    QUALITY=1
fi

# 写入多维度评分
cat > /logs/verifier/reward.json << EOF
{"correctness": $CORRECTNESS, "quality": $QUALITY, "reward": $(( ($CORRECTNESS + $QUALITY) / 2 ))}
EOF
```



**适用：** 需要多维度评估的任务



##### 3\.4 模式四：使用 uv script 依赖声明



```Bash
#!/bin/bash
# test.sh 可以直接调用带有 uv script 依赖声明的 Python 文件
uv run /tests/llm_judge.py
```



**Python 文件头部的依赖声明：**

```Python
# /// script
# dependencies = [
#   "anthropic>=0.75.0",
#   "pydantic==2.12.5",
# ]
# ///
```



**适用：** 需要额外 Python 依赖的验证脚本（如 LLM\-as\-Judge）



---



#### 4\. 容器内路径速查



```Plain Text
路径                              用途
──────────────────────────────────────────────────────
/app/                            Agent 工作目录 (WORKDIR)
/workspace/                      某些任务的工作目录
/tests/                          Harbor 自动上传的 tests/ 目录
/tests/test.sh                   验证入口脚本
/tests/test_state.py             pytest 测试文件
/tests/test_outputs.py           pytest 测试文件
/tests/helpers.sh                共享辅助函数（多步骤任务）
/tests/expected.txt              测试夹具文件
/logs/verifier/reward.txt        ⭐ 单值评分文件（必须写）
/logs/verifier/reward.json       ⭐ 多维度评分文件（可选）
/logs/verifier/ctrf.json         pytest 测试报告
/logs/verifier/test-stdout.txt   测试标准输出
/logs/agent/                     Agent 日志目录
```



---



#### 5\. 常见错误和解决方案



|错误|原因|解决方案|
|---|---|---|
|`RewardFileNotFoundError`|test\.sh 没写 reward 文件<br>|确保写入 `/logs/verifier/reward.txt`|
|`RewardFileEmptyError`|reward 文件为空|检查 echo 命令是否执行|
|`VerifierOutputParseError`|reward 内容不是数字|确保 `echo 1` 而非 `echo pass`|
|`verifier timeout`|test\.sh 运行太久|增大 `timeout_sec` 或优化脚本|
|测试依赖安装失败|网络问题|检查容器网络配置|



---





### 3\)用 Quality Checker 检查自己的 Task

#### 1\. 为什么需要 Quality Checker？



**问题：** 你写的 Task 可能存在各种问题：



|问题类型|示例|后果|
|---|---|---|
|指令不清晰|"写一个好程序"|Agent 不知道该做什么|
|测试不完整|只检查文件存在，不检查内容|Agent 可以"作弊"|
|环境配置错误|Dockerfile 缺少依赖|Agent 无法执行|
|评分标准模糊|reward 范围不合理|评分不可靠|
|参考答案有误|solve\.sh 本身就是错的|Oracle 测试失败|



**Quality Checker 的作用：** 用 LLM 自动审查你的 Task，找出潜在问题。



---



#### 2\. 使用方法



##### 2\.1 基本用法



```Bash
# 检查单个任务
harbor quality-check -p examples/tasks/hello-world

# 检查并指定模型
harbor quality-check -p examples/tasks/hello-world --model claude-sonnet-4-5

# 详细输出
harbor quality-check -p examples/tasks/hello-world --verbose
```



##### 2\.2 批量检查



```Bash
# 检查整个数据集
harbor quality-check -d my-dataset

# 检查目录下所有任务
for dir in examples/tasks/*/; do
  harbor quality-check -p "$dir"
done
```



---



#### 3\. 11 维度质量检查详解



Quality Checker 使用评分量表（Rubric）对任务进行 11 个维度的评估：



##### 维度 1: Instruction Clarity（指令清晰度）



**检查内容：** instruction\.md 是否清晰、无歧义、完整



**常见问题：**

- ❌ "写一个好程序" → 太模糊

- ❌ "优化代码" → 没说优化什么指标

- ✅ "创建 /app/hello\.txt，内容为 Hello, world\!" → 清晰明确

    

**改进建议：**

- 明确输入/输出位置

- 给出具体示例

- 指定格式要求

    

##### 维度 2: Test Completeness（测试完整性）



**检查内容：** 测试是否充分验证了任务的各个方面



**常见问题：**

- ❌ 只检查文件存在，不检查内容

- ❌ 只检查正常输入，不检查边界情况

- ✅ 检查内容正确性 \+ 格式 \+ 边界情况

    

##### 维度 3: Test Reliability（测试可靠性）



**检查内容：** 测试是否稳定、不会误判



**常见问题：**

- ❌ 依赖网络请求（可能超时）

- ❌ 使用随机数（不可复现）

- ✅ 确定性检查，每次结果一致

    

##### 维度 4: Environment Correctness（环境正确性）



**检查内容：** Dockerfile 和环境配置是否正确



**常见问题：**

- ❌ 缺少必要依赖

- ❌ WORKDIR 设置不当

- ❌ 文件权限问题

- ✅ 所有依赖已安装，路径正确

    

##### 维度 5: Solution Correctness（参考答案正确性）



**检查内容：** solve\.sh 是否能正确完成任务



**常见问题：**

- ❌ solve\.sh 本身有 bug

- ❌ solve\.sh 和 test\.sh 的假设不一致

- ✅ solve\.sh 通过所有测试

    

##### 维度 6: Instruction\-Test Alignment（指令\-测试对齐）



**检查内容：** instruction\.md 要求的和 test\.sh 检查的是否一致



**常见问题：**

- ❌ instruction 说"排序"，test 检查"去重"

- ❌ instruction 说"Python"，test 检查"JavaScript"

- ✅ 指令和测试完全对齐

    

##### 维度 7: Anti\-Cheating（防作弊）



**检查内容：** Agent 是否可以通过"作弊"通过测试



**常见问题：**

- ❌ 只检查文件存在 → Agent 可以创建空文件

- ❌ 只检查关键词 → Agent 可以写无关内容

- ✅ 精确匹配 \+ 反作弊验证（如 hello\-multi\-step\-advanced）

    

##### 维度 8: Reward Validity（评分有效性）



**检查内容：** reward 值是否合理、有意义



**常见问题：**

- ❌ reward 始终为 1（太宽松）

- ❌ reward 值超出范围

- ✅ reward 准确反映任务完成度

    

##### 维度 9: Task Difficulty Appropriateness（难度适当性）



**检查内容：** 任务难度是否与 metadata 中的标注一致



**常见问题：**

- ❌ 标注 "easy" 但实际需要复杂算法

- ❌ 标注 "hard" 但只需一行命令

- ✅ 难度标注与实际一致

    

##### 维度 10: Reproducibility（可复现性）



**检查内容：** 任务是否可以稳定复现



**常见问题：**

- ❌ 依赖外部 API（可能不可用）

- ❌ 使用随机数据（每次不同）

- ✅ 完全确定性，可重复运行

    

##### 维度 11: Documentation（文档完整性）



**检查内容：** README\.md 和 task\.toml 的描述是否完整



**常见问题：**

- ❌ 没有 README\.md

- ❌ task\.toml 缺少 description

- ✅ 文档完整，便于理解和使用

    

---



#### 4\. Quality Checker 工作原理



##### 4\.1 源码解析（quality\_checker\.py 核心逻辑）



```Python
class QualityChecker:
    def __init__(
        self,
        task_dir: Path,
        model_name: str,
        rubric_path: Path | None = None,  # 自定义评分量表
    ):
        self._task_dir = task_dir
        self._model_name = model_name
        self._rubric = self._load_rubric(rubric_path)

    async def check(self, verbose: bool = False) -> QualityCheckResult:
        # 1. 构建检查 prompt
        prompt = self._build_prompt()

        # 2. 调用 Claude API（使用 Read/Glob/Grep 工具）
        options = ClaudeAgentOptions(
            permission_mode="bypassPermissions",
            allowed_tools=["Read", "Glob", "Grep"],  # 只读工具
            cwd=str(task_dir),
            model=self._model_name,
            max_thinking_tokens=10000,  # 允许深度思考
            output_format={
                "type": "json_schema",
                "schema": self._response_model.model_json_schema(),
            },
        )

        # 3. 解析结果
        result = QualityCheckResult.model_validate_json(response)
        return result
```



**关键点：**

- Quality Checker 使用 Claude API \+ 工具调用

- 只使用只读工具（Read/Glob/Grep），不会修改任务文件

- 使用结构化输出确保结果可解析

- 支持自定义评分量表

    

##### 4\.2 自定义评分量表



```Bash
# 使用自定义 rubric
harbor quality-check -p my-task --rubric my-rubric.md
```



---



#### 5\. 检查结果解读



##### 5\.1 输出格式



```JSON
{
  "instruction_clarity": {
    "score": 0.9,
    "reasoning": "The instruction is clear and specific...",
    "suggestions": ["Consider adding an example of the expected output format"]
  },
  "test_completeness": {
    "score": 0.7,
    "reasoning": "Tests cover the main functionality but miss edge cases...",
    "suggestions": ["Add test for empty input", "Add test for very large numbers"]
  },
  ...
  "overall_score": 0.82,
  "critical_issues": ["Test does not verify file content, only existence"]
}
```



##### 5\.2 分数解读



|分数范围|含义|建议|
|---|---|---|
|0\.9 \- 1\.0|优秀|可以直接使用|
|0\.7 \- 0\.89|良好|根据建议微调|
|0\.5 \- 0\.69|一般|需要改进|
|0\.3 \- 0\.49|较差|需要重大修改|
|0\.0 \- 0\.29|严重问题|建议重写|



##### 5\.3 优先处理顺序



1. **critical\_issues** — 必须立即修复

2. **score \< 0\.5 的维度** — 需要重点改进

3. **suggestions** — 可选改进建议

    

---



#### 6\. 常见问题修复指南



##### 6\.1 Instruction Clarity 低分



**修复方法：**

```Markdown
# 修复前
Write a function to sort numbers.

# 修复后
Create a Python file at `/app/solution.py` containing a function called
`sort_numbers` that takes a list of integers and returns a new list
sorted in ascending order.

Example:
- Input: [3, 1, 4, 1, 5]
- Output: [1, 1, 3, 4, 5]
```



##### 6\.2 Test Completeness 低分



**修复方法：**

```Bash
# 修复前：只检查文件存在
if [ -f /app/output.txt ]; then
    echo 1 > /logs/verifier/reward.txt
fi

# 修复后：检查内容正确性
EXPECTED="1 1 3 4 5"
ACTUAL=$(cat /app/output.txt 2>/dev/null || echo "")
if [ "$ACTUAL" = "$EXPECTED" ]; then
    echo 1 > /logs/verifier/reward.txt
else
    echo 0 > /logs/verifier/reward.txt
fi
```



##### 6\.3 Anti\-Cheating 低分



**修复方法：**

```Bash
# 修复前：只检查关键词
if grep -q "sorted" /app/output.txt; then ...

# 修复后：精确验证 + 反作弊
# 1. 验证输出格式
if ! [[ "$ACTUAL" =~ ^[0-9\ ]+$ ]]; then
    echo 0 > /logs/verifier/reward.txt
    exit 0
fi

# 2. 验证排序正确性
EXPECTED=$(echo "$ACTUAL" | tr ' ' '\n' | sort -n | tr '\n' ' ' | xargs)
if [ "$ACTUAL" = "$EXPECTED" ]; then
    echo 1 > /logs/verifier/reward.txt
fi
```



##### 6\.4 Environment Correctness 低分



**修复方法：**

```Dockerfile
# 修复前：缺少依赖
FROM ubuntu:24.04
WORKDIR /app

# 修复后：安装必要依赖
FROM ubuntu:24.04
RUN apt-get update && apt-get install -y python3 python3-pip
WORKDIR /app
```



---



#### 7\. Quality Checker \+ Annotator 联合工作流



```Plain Text
1. 创建任务骨架        harbor init
2. 编写任务内容        手动编写 instruction.md / test.sh / Dockerfile
3. 自动生成文档        harbor annotate -p my-task    ← Annotator
4. 质量检查            harbor quality-check -p my-task ← Quality Checker
5. 根据建议修改        手动修改
6. 再次检查            harbor quality-check -p my-task
7. 重复 5-6 直到满意
```



**Annotator 命令：**

```Bash
# 自动生成 README.md 和更新 task.toml 描述
harbor annotate -p my-task

# 批量标注
harbor annotate -d my-dataset

# 覆盖已有标注
harbor annotate -p my-task --overwrite
```

### 4\. Job 管理



#### 4\.1 查看 Job 列表



```Bash
# 列出所有 Job
harbor jobs list

# 查看 Job 详情
harbor jobs info <job-id>
```



#### 4\.2 查看 Trial 状态



```Bash
# 列出 Job 下的所有 Trial
harbor trials list --job <job-id>

# 查看 Trial 详情
harbor trials info <trial-id>

# 查看 Trial 日志
harbor trials logs <trial-id>
```



#### 4\.3 Trial 状态



|状态|含义|
|---|---|
|`pending`|等待执行|
|`running`|正在执行|
|`completed`|执行完成|
|`failed`|执行失败|
|`cancelled`|被取消|
|`timeout`|超时|

### 用 Analyzer 分析结果

---

#### 1\. 为什么需要 Analyzer？



**批量运行后的问题：**



|问题|示例|影响|
|---|---|---|
|任务太难|所有 Agent 都得 0 分<br>|浪费计算资源，无法区分 Agent 能力|
|任务太简单|所有 Agent 都得 1 分|同样无法区分|
|评分不公平|同样的输出，不同 Trial 评分差异大|评估不可靠|
|指令有歧义|Agent 理解不一致|结果不可比|
|测试有漏洞|Agent 作弊通过|评分虚高|



**Analyzer 的作用：** 用 LLM 自动分析 Trial 结果，找出问题并提供改进建议。



---



#### 2\. 使用方法



##### 2\.1 分析 Job



```Bash
# 分析整个 Job
harbor analyze --job <job-id>

# 分析并指定模型
harbor analyze --job <job-id> --model claude-sonnet-4-5

# 分析特定 Trial
harbor analyze --trial <trial-id>
```



##### 2\.2 分析数据集



```Bash
# 分析数据集的所有 Trial
harbor analyze --dataset my-dataset
```



##### 2\.3 分析维度



```Bash
# 只分析特定维度
harbor analyze --job <job-id> --focus difficulty,consistency

# 可用维度：difficulty, consistency, fairness, instruction_quality, test_quality
```



---



#### 3\. Analyzer 工作原理



##### 3\.1 源码解析（analyzer\.py 核心逻辑）



```Python
class Analyzer:
    def __init__(
        self,
        model: str,
        n_concurrent: int = 5,
    ):
        self._model = model
        self._n_concurrent = n_concurrent

    async def analyze_job(self, job_id: str) -> AnalysisResult:
        # 1. 收集 Job 下所有 Trial 的结果
        trials = await self._collect_trials(job_id)

        # 2. 构建分析 prompt
        prompt = self._build_analysis_prompt(trials)

        # 3. 调用 LLM 分析
        result = await self._call_llm(prompt)

        return AnalysisResult.model_validate_json(result)
```



##### 3\.2 分析后端（backend\.py）



```Python
class AnalyzeBackend:
    """LLM-powered analysis backend."""

    async def analyze(
        self,
        trials: list[TrialResult],
        focus: list[str] | None = None,
    ) -> AnalysisResult:
        # 构建 prompt，包含所有 Trial 的结果
        prompt = ANALYZE_JOB_PROMPT.format(
            trial_results=self._format_trials(trials),
            focus_areas=focus,
        )

        # 调用 Claude API
        options = ClaudeAgentOptions(
            permission_mode="bypassPermissions",
            model=self._model,
            output_format={
                "type": "json_schema",
                "schema": AnalysisResult.model_json_schema(),
            },
        )

        response = await self._call_api(options, prompt)
        return AnalysisResult.model_validate_json(response)
```



##### 3\.3 分析 Prompt（analyze\-job\.txt）



Analyzer 使用精心设计的 prompt 来分析结果，核心关注点：



1. **任务难度分布** — 是否有太多全对或全错的任务

2. **Agent 间差异** — 不同 Agent 的表现差异

3. **评分一致性** — 同一任务多次运行的结果是否稳定

4. **异常检测** — 是否有异常的评分模式

5. **改进建议** — 如何改进任务设计

    

---



#### 4\. 分析结果解读



##### 4\.1 输出格式



```JSON
{
  "overall_assessment": "The dataset shows moderate difficulty with some tasks being too easy.",
  "difficulty_analysis": {
    "too_easy": ["task-1", "task-3"],
    "too_hard": ["task-7"],
    "well_calibrated": ["task-2", "task-4", "task-5", "task-6"]
  },
  "consistency_analysis": {
    "high_variance": ["task-8"],
    "low_variance": ["task-1", "task-2", "task-3"]
  },
  "agent_comparison": {
    "best_agent": "claude-code",
    "worst_agent": "codex",
    "significant_differences": ["task-5", "task-8"]
  },
  "recommendations": [
    {
      "task": "task-1",
      "issue": "All agents score 1.0, task is too easy",
      "suggestion": "Add more complex requirements or edge cases"
    },
    {
      "task": "task-7",
      "issue": "All agents score 0.0, task may be unsolvable",
      "suggestion": "Verify the test script and environment setup"
    },
    {
      "task": "task-8",
      "issue": "High variance across runs",
      "suggestion": "Review instruction clarity and test determinism"
    }
  ]
}
```



##### 4\.2 关键指标



|指标|含义|理想范围|
|---|---|---|
|平均通过率|所有 Trial 的平均 reward|0\.3 \- 0\.7|
|任务难度分布|各任务通过率的分布|正态分布|
|评分一致性|同任务多次运行的方差|低方差|
|Agent 区分度|不同 Agent 的表现差异|有显著差异|



---



#### 5\. 根据分析结果改进任务



##### 5\.1 任务太简单（通过率 \> 0\.9）



**诊断：** 所有 Agent 都能轻松通过



**改进方法：**

- 增加任务复杂度

- 添加边界情况测试

- 提高评分标准

- 减少提示信息

    

```Bash
# 修改前：只要文件存在就给分
if [ -f /app/output.txt ]; then echo 1 > reward.txt; fi

# 修改后：检查内容正确性 + 格式 + 边界情况
CONTENT=$(cat /app/output.txt)
EXPECTED=$(python3 -c "print(sorted([3,1,4,1,5]))")
if [ "$CONTENT" = "$EXPECTED" ]; then echo 1 > reward.txt; else echo 0 > reward.txt; fi
```



##### 5\.2 任务太难（通过率 \< 0\.1）



**诊断：** 几乎没有 Agent 能通过



**改进方法：**

- 简化任务要求

- 增加提示信息

- 检查测试脚本是否正确

- 检查环境配置

    

```Bash
# 检查 Oracle Agent 是否能通过
harbor run -p my-task --agent oracle

# 如果 Oracle 也通不过，说明任务本身有问题
```



##### 5\.3 评分不一致（高方差）



**诊断：** 同一任务多次运行，结果差异大



**可能原因：**

- instruction\.md 有歧义

- test\.sh 不确定性（依赖网络、随机数等）

- Agent 行为不确定（温度过高）

    

**改进方法：**

- 使 instruction 更明确

- 使 test\.sh 完全确定性

- 检查 LLM\-as\-Judge 的温度设置

    

##### 5\.4 Agent 无区分度



**诊断：** 所有 Agent 表现差不多



**改进方法：**

- 增加需要不同能力的任务

- 调整评分维度

- 增加任务难度梯度

    

---



#### 6\. 分析工作流



```Plain Text
批量运行 Job
     ↓
harbor analyze --job <job-id>
     ↓
阅读分析报告
     ↓
识别问题任务
     ↓
修改任务（instruction / test / environment）
     ↓
harbor quality-check -p <problem-task>
     ↓
重新运行
harbor run -p <problem-task> --agent oracle
     ↓
再次批量运行
harbor run -d my-dataset --agent claude-code
     ↓
再次分析
harbor analyze --job <new-job-id>
     ↓
迭代直到满意
```



---



#### 7\. 高级分析技巧



##### 7\.1 对比不同模型



```Bash
# 运行不同模型
harbor run -d my-dataset --agent claude-code --model anthropic/claude-sonnet-4-6
harbor run -d my-dataset --agent claude-code --model anthropic/claude-opus-4-1
harbor run -d my-dataset --agent claude-code --model anthropic/claude-haiku-4-5

# 对比分析
harbor analyze --job <sonnet-job-id> --job <opus-job-id> --job <haiku-job-id>
```



##### 7\.2 聚焦特定维度



```Bash
# 只关注难度分析
harbor analyze --job <job-id> --focus difficulty

# 只关注一致性
harbor analyze --job <job-id> --focus consistency
```



##### 7\.3 导出分析结果



```Bash
# 导出为 JSON
harbor analyze --job <job-id> --output analysis.json

# 导出为 CSV
harbor analyze --job <job-id> --output analysis.csv
```

### harbor核心专业术语

|术语|英文/缩写|通俗解释|
|---|---|---|
|**Task**|Task / Task Bundle|一个完整的编程题包，包含题目描述、初始代码、验证脚本等。对应 `tasks/xxx` 目录。|
|**Agent**|Agent|实际干活的 "AI 程序员"。Harbor 内置 `oracle`（跑参考答案）、`claude-code`、`qwen-coder` 等。|
|**Model**|Model|Agent 调用的大模型，如 `qwen3.7-max`、`anthropic/claude-opus-4-8`。|
|**Trial**|Trial|一次完整的 "Agent 做题" 过程，从启动环境到 Verifier 打分结束。|
|**Job**|Job|一次 `harbor run` 调用产生的整体运行记录，可包含多个 trial。结果保存在 `jobs/时间戳/`。|
|**Verifier**|Verifier|评分器。Harbor 运行 `tests/test.sh`，并从 `/logs/verifier/reward.txt` 或 `/logs/verifier/reward.json` 读取 `0.0 ~ 1.0` 的分数。|
|**Oracle**|Oracle|已知正确的参考答案。跑 Oracle 是为了验证 task 本身没问题（Agent 不是笨蛋，是题目太难了）。|
|**Reward**|Reward|Verifier 给出的最终分数，`1.0` 满分，`0.0` 完全失败。|
|**Dataset**|Dataset|一组 task 的集合，如 `terminal-bench@2.0`。可以从 Harbor registry 下载。|
|**Environment Backend**|Backend / `-e`|运行容器的环境，常用 `docker`（本地），也可接 `daytona`、`e2b` 等云端沙箱。|
|**pass@1**|pass@1<br>|每个 task 只跑 1 次，取这次 reward。|
|**pass@k**|pass@k|每个 task 独立跑 k 次，只要 1 次通过就算通过。|
|**Reward Kit**|harbor\-rewardkit|可选的独立 Python 包，提供 LLM Judge（代码质量评估）。|



---



