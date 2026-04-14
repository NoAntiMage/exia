package impl

import (
	"context"
	"exia/core/db/mo"
	"exia/types"
	"fmt"

	"gorm.io/gorm"
)

func (d *Store) CreateUser(ctx context.Context, user mo.User) (newUser mo.User, err error) {
	if err = d.DB.WithContext(ctx).
		Create(&user).Error; err != nil {
		return
	}
	newUser = user
	return
}

func (d *Store) CreateUsers(ctx context.Context, users []mo.User) (err error) {
	if len(users) == 0 {
		return fmt.Errorf("user list is empty")
	}
	if err = d.DB.WithContext(ctx).
		CreateInBatches(users, 50).Error; err != nil {
		return
	}
	return
}

func (d *Store) UpdateUser(ctx context.Context, id int, userCond mo.User, rows []string) (err error) {
	if id <= 0 {
		err = fmt.Errorf("id is illegal: %v", id)
		return
	}
	return d.DB.WithContext(ctx).
		Model(&mo.User{}).
		Select(rows).Omit("id", "created_at", "deleted_at", "is_del").
		Where("id=?", id).
		Updates(userCond).Error
}

func (d *Store) SaveUser(ctx context.Context, user mo.User) (err error) {
	if user.Id <= 0 {
		err = fmt.Errorf("id is illegal: %v", user.Id)
		return
	}
	return d.DB.WithContext(ctx).
		Model(&mo.User{}).
		Select("*").Omit("id", "created_at", "deleted_at", "is_del").
		Where("id=?", user.Id).
		Updates(user).Error
}

func (d *Store) UpdateUsers(ctx context.Context, userIds []int, userCond mo.User, rows []string) (err error) {
	if len(userIds) == 0 {
		return fmt.Errorf("ids must not be null")
	}
	return d.DB.WithContext(ctx).
		Model(&mo.User{}).
		Select(rows).
		Where("id in (?)", userIds).
		Updates(userCond).Error
}

func (d *Store) SaveUsers(ctx context.Context, users []mo.User) (err error) {
	if len(users) == 0 {
		return fmt.Errorf("user list is empty")
	}
	err = d.DB.WithContext(ctx).
		Session(&gorm.Session{PrepareStmt: true}).
		Transaction(func(tx *gorm.DB) error {
			for _, user := range users {
				if user.Id <= 0 {
					return fmt.Errorf("id is illegal: %v", user.Id)
				}
				if txErr := tx.
					Select("*").Omit("id", "created_at", "deleted_at", "is_del").
					Where("id=?", user.Id).
					Updates(&user).Error; txErr != nil {
					return txErr
				}
			}
			return nil
		})
	return
}

func (d *Store) DeleteUser(ctx context.Context, userId int) error {
	if userId <= 0 {
		return fmt.Errorf("id is illegal: %v", userId)
	}
	return d.DB.WithContext(ctx).Delete(&mo.User{}, userId).Error
}

func (d *Store) DeleteUsers(ctx context.Context, userIds []int) error {
	if len(userIds) == 0 {
		return fmt.Errorf("ids must not be null")
	}
	return d.DB.WithContext(ctx).Delete(&mo.User{}, userIds).Error
}

func (d *Store) GetUserById(ctx context.Context, userId int) (user mo.User, err error) {
	if userId <= 0 {
		err = fmt.Errorf("id is illegal: %v", userId)
		return
	}
	err = d.DB.WithContext(ctx).First(&user, userId).Error
	return
}

func (d *Store) GetUser(ctx context.Context,
	fns ...types.DbOpt,
) (user mo.User, err error) {
	var conn *gorm.DB
	conn = d.DB.WithContext(ctx)
	for _, fn := range fns {
		conn = fn(conn)
	}
	err = conn.First(&user).Error
	return
}

func (d *Store) GetUsers(ctx context.Context,
	fns ...types.DbOpt,
) (users []mo.User, count int, err error) {
	users = make([]mo.User, 0)
	var conn *gorm.DB
	conn = d.DB.WithContext(ctx)
	var num int64
	if err = conn.Model(&mo.User{}).Count(&num).Error; err != nil {
		return
	}
	count = int(num)

	for _, fn := range fns {
		conn = fn(conn)
	}

	err = conn.Find(&users).Error
	return
}
