package impl

import (
	"context"
	"exia/core/db/mo"
	"fmt"
)

func (d *Store) AddPermsToRole(ctx context.Context, roleId int, permIds []int) error {
	if roleId <= 0 || len(permIds) == 0 {
		return fmt.Errorf("illegal params")
	}
	var relations []mo.RoleToPerm
	for _, permId := range permIds {
		relations = append(relations, mo.RoleToPerm{
			RoleId: roleId,
			PermId: permId,
		})
	}

	return d.DB.Statement.WithContext(ctx).CreateInBatches(&relations, 50).Error
}

func (d *Store) AddRolesToPerm(ctx context.Context, permId int, roleIds []int) error {
	if permId <= 0 || len(roleIds) == 0 {
		return fmt.Errorf("illegal params")
	}
	var relations []mo.RoleToPerm
	for _, roleId := range roleIds {
		relations = append(relations, mo.RoleToPerm{
			RoleId: roleId,
			PermId: permId,
		})
	}
	return d.DB.WithContext(ctx).CreateInBatches(&relations, 50).Error
}

func (d *Store) GetPermsByRoles(ctx context.Context, roleIds ...int) (permIds []int, err error) {
	err = d.DB.WithContext(ctx).
		Model(&mo.RoleToPerm{}).
		Where("role_id in (?)", roleIds).
		Pluck("perm_id", &permIds).Error
	return

}

func (d *Store) GetRolesByPerms(ctx context.Context, permIds ...int) (roleIds []int, err error) {
	err = d.DB.WithContext(ctx).
		Model(&mo.RoleToPerm{}).
		Where("perm_id in (?)", permIds).
		Pluck("role_id", &roleIds).Error
	return

}

func (d *Store) DeletePermsFromRole(ctx context.Context, roleId int, permIds []int) error {
	if roleId <= 0 || len(permIds) == 0 {
		return fmt.Errorf("illegal params")
	}
	return d.DB.WithContext(ctx).
		Where("role_id = ?", roleId).
		Where("perm_id in (?)", permIds).
		Delete(&mo.RoleToPerm{}).Error
}

func (d *Store) DeleteRolesFromPerm(ctx context.Context, permId int, roleIds []int) error {
	if permId <= 0 || len(roleIds) == 0 {
		return fmt.Errorf("illegal params")
	}
	return d.DB.WithContext(ctx).
		Where("perm_id = ?", permId).
		Where("role_id in (?)", roleIds).
		Delete(&mo.RoleToPerm{}).Error
}

func (d *Store) GetRoleToPerm(ctx context.Context, roleId int, permId int) (relation mo.RoleToPerm, err error) {
	err = d.DB.WithContext(ctx).Where("role_id = ?", roleId).Where("perm_id = ?", permId).First(&relation).Error
	return
}

func (d *Store) UpdateRoleToPerm(ctx context.Context, relation *mo.RoleToPerm) (err error) {
	return fmt.Errorf("not implement")
}
