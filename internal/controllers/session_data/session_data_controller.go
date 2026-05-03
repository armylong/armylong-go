package session_data

import (
	"context"

	sessionDataBiz "github.com/armylong/armylong-go/internal/business/session_data"
	sessionDataCs "github.com/armylong/armylong-go/internal/cs/session_data"
	"github.com/armylong/armylong-go/internal/middlewares"
)

type SessionDataController struct{}

func (c *SessionDataController) ActionSessionData(ctx context.Context, req *sessionDataCs.SessionDataRequest) (sessionDataCs.SessionDataResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	data, err := sessionDataBiz.SessionDataBusiness.GetSessionData(ctx, uid, req.Keys)
	if err != nil {
		return nil, err
	}
	return data, nil
}
