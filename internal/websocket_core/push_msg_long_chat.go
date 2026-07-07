package websocketcore

import (
	"context"

	wsconfig "github.com/armylong/armylong-go/internal/common/config/ws_config"
	libWs "github.com/armylong/go-library/service/websocket"
)

// pushToMembers 通过WebSocket推送消息给在线成员，统一走 PushToGroup 频道推送
func LongChatPushMsgToMembers(ctx context.Context, chatId string, fromUid int64, pushData any) {
	manager := GetManager(ConnLongChat)
	if manager == nil {
		return
	}

	wsMsg := libWs.NewMessage(fromUid, chatId, wsconfig.WsTypeLongChat, pushData)
	manager.PushToGroup(chatId, wsMsg)
}
