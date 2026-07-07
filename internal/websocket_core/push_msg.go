package websocketcore

import (
	"context"
	"fmt"

	"github.com/armylong/armylong-go/internal/common/config"
	libWs "github.com/armylong/go-library/service/websocket"
)

// 公共底层方法 向指定uid发送消息
func PushMsgToUid(connName string, from, to, msgType string, uid int64, data any) error {

	if connName == "" {
		return fmt.Errorf("connName不能为空")
	}
	if from == "" {
		return fmt.Errorf("from不能为空")
	}
	if to == "" {
		return fmt.Errorf("to不能为空")
	}
	if msgType == "" {
		return fmt.Errorf("msgType不能为空")
	}
	if uid <= 0 {
		return fmt.Errorf("uid不能为空")
	}
	if data == nil {
		return fmt.Errorf("data不能为空")
	}

	manager := GetManager(connName)
	if manager == nil {
		return fmt.Errorf("连接管理器不存在")
	}

	wsMsg := libWs.NewMessage(from, to, msgType, data)
	manager.PushToUsers([]int64{uid}, wsMsg)

	return nil
}

// pushToMembers 通过WebSocket推送消息给在线成员，统一走 PushToGroup 频道推送
func LongChatPushMsgToMembers(ctx context.Context, chatId string, fromUid int64, pushData any) {
	manager := GetManager(ConnLongChat)
	if manager == nil {
		return
	}

	wsMsg := libWs.NewMessage(fromUid, chatId, config.WsTypeLongChat, pushData)
	manager.PushToGroup(chatId, wsMsg)
}

// long-cli业务 向指定uid发送消息
func LongCliPushMsgToUid(from, to, msgType string, uid int64, data any) error {

	var connName string
	switch to {
	case MsgRoleWeb:
		connName = ConnLongCliWeb
	case MsgRoleAgent:
		connName = ConnLongCliAgent
	default:
		return fmt.Errorf("to值错误")
	}

	return PushMsgToUid(connName, from, to, msgType, uid, data)
}
