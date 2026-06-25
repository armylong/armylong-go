package config

// WebSocket推送消息类型常量
// 业务层通过 libWs.NewMessage(TypeXxx, data) 构造消息，调用 ws.GetManager([ws.Register注册的业务名]).PushToUsers(uids, msg) 推送

// 拼拼坐
const (
	WsTypeOrderMatched      = "order_matched"       // 订单匹配成功，司机接单
	WsTypeOrderCancelled    = "order_cancelled"     // 订单被取消
	WsTypeTripStatusChanged = "trip_status_changed" // 行程状态变更（出发/到达/完成等）
	WsTypeNewOrder          = "new_order"           // 司机端收到新匹配订单
)
