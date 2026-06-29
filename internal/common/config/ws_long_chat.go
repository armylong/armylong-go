package config

// WebSocket推送消息类型常量
// 业务层通过 libWs.NewMessage(TypeXxx, data) 构造消息，调用 ws.GetManager(ConnLongChat).PushToUsers(uids, msg) 推送

// 龙聊消息类型常量
const (
	WsTypeLongChat = "long_chat"
)
