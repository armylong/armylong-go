package websocketcore

import (
	"fmt"

	wsconfig "github.com/armylong/armylong-go/internal/common/config/ws_config"
	"github.com/armylong/go-library/service/snowflake"
)

type LongCliCommandMsg struct {
	MsgId   string `json:"msg_id"`
	Command string `json:"command"`
}

// long-cli业务 向指定uid发送消息
func LongCliPushMsgToUid(from, to, msgType string, uid int64, data any) error {

	var connName string
	switch to {
	case wsconfig.MsgRoleWeb:
		connName = ConnLongCliWeb
	case wsconfig.MsgRoleAgent:
		connName = ConnLongCliAgent
	default:
		return fmt.Errorf("to值错误")
	}

	return PushMsgToUid(connName, from, to, msgType, uid, data)
}

func generateMsgId() string {
	return fmt.Sprintf("cmd_%d", snowflake.Generate())
}

// long-cli业务 向指定uid发送command消息
func LongCliPushCommandToUid(from, to, msgType string, uid int64, command string) (msgId string, err error) {

	msgId = generateMsgId()

	commandMsg := LongCliCommandMsg{
		MsgId:   msgId,
		Command: command,
	}

	err = LongCliPushMsgToUid(from, to, msgType, uid, commandMsg)
	return msgId, err
}
