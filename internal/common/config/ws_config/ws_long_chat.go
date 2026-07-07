package wsconfig

// WebSocket消息类型常量
// 业务层通过 libWs.NewMessage(from, to, TypeXxx, data) 构造消息

// 龙聊消息类型常量
const (
	WsTypeLongChat = "long_chat"
)
