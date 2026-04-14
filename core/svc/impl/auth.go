package impl

import (
	"context"
	"exia/core/api/types"
	"exia/core/db/repo"
	"exia/pkg/tokenx"
	typ "exia/types"
)

func (s *Service) Login(ctx context.Context, req types.LoginReq) (token string, err error) {
	user, err := s.Store.GetUser(ctx, repo.WithUsername(req.Username), repo.WithPassword(req.Password))
	if err != nil {
		return
	}
	token, err = tokenx.GenerateToken(user.Username)
	if err != nil {
		return
	}

	roleIds, err := s.Store.GetRolesByUsers(ctx, user.Id)
	if err != nil {
		return
	}
	permIds, err := s.Store.GetPermsByRoles(ctx, roleIds...)
	if err != nil {
		return
	}
	roles, _, err := s.Store.GetRoles(ctx, repo.WithIds(roleIds))
	if err != nil {
		return
	}
	perms, _, err := s.Store.GetPerms(ctx, repo.WithIds(permIds))
	if err != nil {
		return
	}

	var userSession typ.UserSession = typ.UserSession{
		Username: "",
		Roles:    make([]string, 0),
		Perms:    make([]string, 0),
	}
	userSession.Username = user.Username
	for _, role := range roles {
		userSession.Roles = append(userSession.Roles, role.RoleKey)
	}
	for _, perm := range perms {
		userSession.Perms = append(userSession.Perms, perm.PermKey)
	}

	if err = tokenx.SetSession(token, userSession); err != nil {
		return
	}
	return
}

func (s *Service) Logout(ctx context.Context, username string) error {
	return tokenx.RemoveSession(username)
}
