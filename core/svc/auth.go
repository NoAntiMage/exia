package svc

import (
	"context"
	"exia/core/api/types"
)

type AuthSvc interface {
	Login(ctx context.Context, req types.LoginReq) (token string, err error)
	Logout(ctx context.Context, username string) error
	// MyUserInfo(ctx context.Context) (userInfo types.UserInfoResp, err error)
}
