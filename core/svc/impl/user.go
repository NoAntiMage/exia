package impl

import (
	"context"
	"exia/core/api/errs"
	"exia/core/db/mo"
	"exia/core/db/repo"
	"exia/pkg/encryptx"

	"github.com/pkg/errors"
)

func (s *Service) CreateUser(ctx context.Context, user mo.User) (newUser mo.User, err error) {
	userRepo, ok := s.Store.(repo.UserRepo)
	if !ok {
		err = errs.ErrStoreNotFound
		return
	}

	user.Passwd = encryptx.Md5Encrypt(user.Password)
	user.UserType = "user"

	newUser, err = userRepo.CreateUser(ctx, user)
	if err != nil {
		return
	}
	newUser.Password = ""
	return
}

func (s *Service) GetUserByUsername(ctx context.Context, username string) (targetUser mo.User, err error) {
	userRepo, ok := s.Store.(repo.UserRepo)
	if !ok {
		err = errs.ErrStoreNotFound
		return
	}

	return userRepo.GetUser(ctx, repo.WithUsername(username))
}

func (s *Service) DeleteUser(ctx context.Context, user mo.User) (err error) {
	userRepo, ok := s.Store.(repo.UserRepo)
	if !ok {
		return errs.ErrStoreNotFound
	}

	if user.Username == "admin" {
		return errors.Wrapf(errors.New("del admin is not allowed"), "username = %s", user.Username)
	}
	err = userRepo.DeleteUser(ctx, user.Id)
	return errors.Wrapf(err, "delete user %v fail", user.Id)

}
