package impl

import (
	"context"
	"exia/core/db/mo"
	"exia/types"
	"fmt"

	"gorm.io/gorm"
)

func (d *Store) CreateRole(ctx context.Context, role mo.Role) (newRole mo.Role, err error) {
	if err = d.DB.WithContext(ctx).
		Create(&role).Error; err != nil {
		return
	}
	newRole = role
	return
}

func (d *Store) CreateRoles(ctx context.Context, roles []mo.Role) (err error) {
	if len(roles) == 0 {
		return fmt.Errorf("role list is empty")
	}
	if err = d.DB.WithContext(ctx).
		CreateInBatches(roles, 50).Error; err != nil {
		return
	}
	return
}

func (d *Store) UpdateRole(ctx context.Context, id int, roleCond mo.Role, rows []string) (err error) {
	if id <= 0 {
		err = fmt.Errorf("id is illegal: %v", id)
		return
	}
	return d.DB.WithContext(ctx).
		Model(&mo.Role{}).
		Select(rows).Omit("id", "created_at", "deleted_at", "is_del").
		Where("id=?", id).
		Updates(roleCond).Error
}

func (d *Store) SaveRole(ctx context.Context, role mo.Role) (err error) {
	if role.Id <= 0 {
		err = fmt.Errorf("id is illegal: %v", role.Id)
		return
	}
	return d.DB.WithContext(ctx).
		Model(&mo.Role{}).
		Select("*").Omit("id", "created_at", "deleted_at", "is_del").
		Where("id=?", role.Id).
		Updates(role).Error
}

func (d *Store) UpdateRoles(ctx context.Context, roleIds []int, roleCond mo.Role, rows []string) (err error) {
	if len(roleIds) == 0 {
		return fmt.Errorf("ids must not be null")
	}
	return d.DB.WithContext(ctx).
		Model(&mo.Role{}).
		Select(rows).
		Where("id in (?)", roleIds).
		Updates(roleCond).Error
}

func (d *Store) SaveRoles(ctx context.Context, roles []mo.Role) (err error) {
	if len(roles) == 0 {
		return fmt.Errorf("role list is empty")
	}
	err = d.DB.WithContext(ctx).
		Session(&gorm.Session{PrepareStmt: true}).
		Transaction(func(tx *gorm.DB) error {
			for _, role := range roles {
				if role.Id <= 0 {
					return fmt.Errorf("id is illegal: %v", role.Id)
				}
				if txErr := tx.
					Select("*").Omit("id", "created_at", "deleted_at", "is_del").
					Where("id=?", role.Id).
					Updates(&role).Error; txErr != nil {
					return txErr
				}
			}
			return nil
		})
	return
}

func (d *Store) DeleteRole(ctx context.Context, roleId int) error {
	if roleId <= 0 {
		return fmt.Errorf("id is illegal: %v", roleId)
	}
	return d.DB.WithContext(ctx).Delete(&mo.Role{}, roleId).Error
}

func (d *Store) DeleteRoles(ctx context.Context, roleIds []int) error {
	if len(roleIds) == 0 {
		return fmt.Errorf("ids must not be null")
	}
	return d.DB.WithContext(ctx).Delete(&mo.Role{}, roleIds).Error
}

func (d *Store) GetRoleById(ctx context.Context, roleId int) (role mo.Role, err error) {
	if roleId <= 0 {
		err = fmt.Errorf("id is illegal: %v", roleId)
		return
	}
	err = d.DB.WithContext(ctx).First(&role, roleId).Error
	return
}

func (d *Store) GetRole(ctx context.Context,
	fns ...types.DbOpt,
) (role mo.Role, err error) {
	var conn *gorm.DB
	conn = d.DB.WithContext(ctx)
	for _, fn := range fns {
		conn = fn(conn)
	}
	err = conn.First(&role).Error
	return
}

func (d *Store) GetRoles(ctx context.Context,
	fns ...types.DbOpt,
) (roles []mo.Role, count int, err error) {
	roles = make([]mo.Role, 0)
	var conn *gorm.DB
	conn = d.DB.WithContext(ctx)
	var num int64
	if err = conn.Model(&mo.Role{}).Count(&num).Error; err != nil {
		return
	}
	count = int(num)

	for _, fn := range fns {
		conn = fn(conn)
	}

	err = conn.Find(&roles).Error
	return
}
