package impl

import (
	"context"
	"exia/core/db/mo"
	"fmt"
)

func (d *Store) AddRolesToUser(ctx context.Context, userId int, roleIds []int) error {
	if userId <= 0 || len(roleIds) == 0 {
		return fmt.Errorf("illegal params")
	}
	var relations []mo.UserToRole
	for _, roleId := range roleIds {
		relations = append(relations, mo.UserToRole{
			UserId: userId,
			RoleId: roleId,
		})
	}

	return d.DB.Statement.WithContext(ctx).CreateInBatches(&relations, 50).Error
}

func (d *Store) AddUsersToRole(ctx context.Context, roleId int, userIds []int) error {
	if roleId <= 0 || len(userIds) == 0 {
		return fmt.Errorf("illegal params")
	}
	var relations []mo.UserToRole
	for _, userId := range userIds {
		relations = append(relations, mo.UserToRole{
			UserId: userId,
			RoleId: roleId,
		})
	}
	return d.DB.WithContext(ctx).CreateInBatches(&relations, 50).Error
}

func (d *Store) GetRolesByUsers(ctx context.Context, userIds ...int) (roleIds []int, err error) {
	err = d.DB.WithContext(ctx).
		Model(&mo.UserToRole{}).
		Where("user_id in (?)", userIds).
		Pluck("role_id", &roleIds).Error
	return

}

func (d *Store) GetUsersByRoles(ctx context.Context, roleIds ...int) (userIds []int, err error) {
	err = d.DB.WithContext(ctx).
		Model(&mo.UserToRole{}).
		Where("role_id in (?)", roleIds).
		Pluck("user_id", &userIds).Error
	return
}

func (d *Store) DeleteRolesFromUser(ctx context.Context, userId int, roleIds []int) error {
	if userId <= 0 || len(roleIds) == 0 {
		return fmt.Errorf("illegal params")
	}
	return d.DB.WithContext(ctx).
		Where("user_id = ?", userId).
		Where("role_id in (?)", roleIds).
		Delete(&mo.UserToRole{}).Error
}

func (d *Store) DeleteUsersFromRole(ctx context.Context, roleId int, userIds []int) error {
	if roleId <= 0 || len(userIds) == 0 {
		return fmt.Errorf("illegal params")
	}
	return d.DB.WithContext(ctx).
		Where("role_id = ?", roleId).
		Where("user_id in (?)", userIds).
		Delete(&mo.UserToRole{}).Error
}

func (d *Store) GetUserToRole(ctx context.Context, userId int, roleId int) (relation mo.UserToRole, err error) {
	err = d.DB.WithContext(ctx).Where("user_id = ?", userId).Where("role_id = ?", roleId).First(&relation).Error
	return
}

func (d *Store) UpdateUserToRole(ctx context.Context, relation *mo.UserToRole) (err error) {
	return fmt.Errorf("not implement")
}
