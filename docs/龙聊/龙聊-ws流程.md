# 龙聊 - WebSocket 流程

## 一、连接建立

### 前端发起连接

```javascript
const ws = new WebSocket('ws://你的域名/ws?token=你的登录token')
```

浏览器底层会发起一个 HTTP GET 请求，携带特殊头部：

```
GET /ws?token=xxx HTTP/1.1
Upgrade: websocket
Connection: Upgrade
...
```

### 后端路由匹配

`internal/controllers/routers.go` 中注册：

```go
ws.Init()                          // 初始化连接管理器 + 订阅 Redis
engine.GET("/ws", ws.HandleWebSocket)  // 注册 WebSocket 路由
```

这是一个普通的 Gin GET 路由，跟 HTTP 接口注册方式一样。

### HandleWebSocket 处理流程

`internal/websocket/handler.go`：

```
1. ctx.Query("token") 取出 token
2. middlewares.LoadUserByToken(token) 校验 token，拿到用户信息
3. 校验失败 → 返回 401，连接拒绝
4. 校验成功 → libWs.Upgrade(ctx) 把 HTTP 连接升级为 WebSocket
5. Manager.AddConn(uid, conn) 将连接加入管理器
   - 内部自动调用 groupResolver.GetGroups(uid) 加入群组
6. 进入读取循环，SetReadDeadline 60秒无消息则断开
7. 断开时 Manager.RemoveConn(uid, client) 清理连接
```

### 连接管理器（ConnManager）

`go-library/service/websocket/manager.go`：

- 维护 uid → []*Client 的映射（一个用户可能多个设备同时在线）
- 维护 group → map[uid] 的映射（群组关系）
- 通过 Redis Pub/Sub 实现跨进程消息推送

## 二、消息推送

### 推送场景

只有"别人给你发消息"才走 WebSocket 推送，因为服务端需要主动推给客户端。

### 推送流程

```
用户A发消息 → HTTP POST /long_chat/message/send
  → MessageBusiness.SendMessage()
    → 1. 校验聊天状态、成员身份
    → 2. 插入消息到 tb_long_chat_message
    → 3. 更新所有参与者的 tb_long_chat_list（last_msg、unread）
    → 4. pushToMembers() 推送 WebSocket
      → chatModel.TbLongChatMemberModel.ListUidsByChatId() 拿到所有成员uid
      → 构造推送数据: {chat_id, msg_id, from_uid, msg_type, content, created_at}
      → libWs.NewMessage("long_chat", data) 构造消息
      → ws.Manager.PushToUsers(uids, msg) 推送
        → 本实例的在线用户: 直接写 WebSocket 连接
        → 其他实例的在线用户: 发布到 Redis Pub/Sub
```

### 跨进程推送

```
实例A: 用户A发消息 → PushToUsers([A, B, C])
  → A 在本实例 → 直接推送
  → B 在本实例 → 直接推送
  → C 不在本实例 → 发布到 Redis channel "armylong:ws:push"

实例B: 订阅了 Redis channel "armylong:ws:push"
  → 收到消息 → 解析目标 uid → C 在本实例 → 直接推送
```

### 推送消息格式

```json
{
  "type": "long_chat",
  "data": "{\"chat_id\":\"123\",\"msg_id\":\"456\",\"from_uid\":1,\"msg_type\":\"text\",\"content\":\"你好\",\"created_at\":\"2026-06-10T12:00:00Z\"}"
}
```

前端收到后：

```javascript
ws.onmessage = function(event) {
  const msg = JSON.parse(event.data)
  if (msg.type === 'long_chat') {
    const chatData = JSON.parse(msg.data)
    // 更新聊天列表、弹出通知等
  }
}
```

## 三、HTTP 接口（拉取数据）

前端打开页面时主动请求数据，走 HTTP：

| 场景 | 方式 | 说明 |
|---|---|---|
| 打开龙聊首页，看聊天列表 | HTTP GET | 拉取 list 表数据 |
| 进入聊天详情，看历史消息 | HTTP GET | 分页拉取消息记录 |
| 打开通讯录，看好友列表 | HTTP GET | 拉取好友数据 |
| 搜索用户加好友 | HTTP POST | 搜索 + 发起请求 |
| 加好友/同意/拒绝 | HTTP POST | 操作后通过 WebSocket 通知对方 |
| 发消息 | HTTP POST | 后端处理后通过 WebSocket 推给对方 |
| 清零未读 | HTTP POST | 打开聊天详情时调用 |

## 四、完整交互流程

### 单聊流程

```
1. A 登录 → HTTP POST /auth/login → 拿到 token
2. A 建立 WebSocket → new WebSocket('/ws?token=xxx')
3. A 打开龙聊首页 → HTTP GET /long_chat/list → 拿到聊天列表
4. A 点击 B 发消息 → HTTP POST /long_chat/message/send {chat_id, msg_type, content}
5. 后端处理:
   - 插入消息
   - 更新 A 和 B 的聊天列表（last_msg、unread）
   - WebSocket 推送给 B（B 在线则实时收到）
6. B 收到 WebSocket 消息 → 更新页面
7. B 打开聊天详情 → HTTP GET /long_chat/message/list → 拿历史消息
8. B 打开聊天详情时 → HTTP POST /long_chat/message/clear_unread → 清零未读
```

### 群聊流程

```
1. A 创建群 → HTTP POST /long_chat/chat/create_group {group_name, member_uids}
2. 后端创建: chat记录 + 所有成员的member记录 + 所有成员的list记录
3. A 在群里发消息 → HTTP POST /long_chat/message/send
4. 后端处理:
   - 插入消息
   - 更新所有成员的聊天列表
   - WebSocket 推送给所有在线成员（除发送者）
5. 成员收到推送 → 更新页面
```

### 好友流程

```
1. A 搜索用户 → HTTP GET /long_chat/friend/search?keyword=xxx
2. A 添加好友 → HTTP POST /long_chat/friend/add {friend_uid}
3. 后端创建双向记录: (A, B, accepted) + (B, A, pending)
4. B 查看好友请求 → HTTP GET /long_chat/friend/pending
5. B 同意 → HTTP POST /long_chat/friend/accept {friend_uid}
6. 后端更新: (B, A, accepted)
```

## 五、WebSocket 连接管理

### 心跳检测

- 服务端：SetReadDeadline 60秒，无消息则断开
- 前端：ws.js 内置心跳，每30秒发 ping，服务端回 pong

### 断线重连

- 前端 ws.js 内置自动重连，指数退避（1s → 2s → 4s → 8s → 最大30s）
- 重连时重新带上 token 鉴权
- 重连成功后前端应重新拉取聊天列表，补齐离线期间的消息

### 多设备

- 同一 uid 可以有多个 WebSocket 连接（手机+电脑）
- Manager 维护 uid → []*Client 映射
- 推送时遍历该 uid 的所有连接，全部推送
