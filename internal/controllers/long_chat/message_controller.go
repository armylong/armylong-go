package long_chat

import (
	"context"

	longChatBiz "github.com/armylong/armylong-go/internal/business/long_chat"
	"github.com/armylong/armylong-go/internal/middlewares"
	longChatCs "github.com/armylong/armylong-go/internal/cs/long_chat"
)

// MessageController 消息管理
type MessageController struct{}

// 发送消息
func (c *MessageController) ActionSendMessage(ctx context.Context, req *longChatCs.SendMessageRequest) (*longChatCs.SendMessageResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	msg, err := longChatBiz.MessageBusiness.SendMessage(req.ChatId, uid, req.MsgType, req.Content)
	if err != nil {
		return nil, err
	}
	return &longChatCs.SendMessageResponse{Msg: msg}, nil
}

// 历史消息
func (c *MessageController) ActionListMessages(ctx context.Context, req *longChatCs.ListMessagesRequest) (*longChatCs.ListMessagesResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	limit := req.Limit
	if limit <= 0 {
		limit = 20
	}
	list, err := longChatBiz.MessageBusiness.ListMessages(req.ChatId, uid, limit, req.Offset)
	if err != nil {
		return nil, err
	}
	return &longChatCs.ListMessagesResponse{Uid: uid, List: list}, nil
}

// 清零未读
func (c *MessageController) ActionClearUnread(ctx context.Context, req *longChatCs.ClearUnreadRequest) (*longChatCs.ClearUnreadResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	if err := longChatBiz.MessageBusiness.ClearUnread(req.ChatId, uid); err != nil {
		return nil, err
	}
	return &longChatCs.ClearUnreadResponse{}, nil
}
