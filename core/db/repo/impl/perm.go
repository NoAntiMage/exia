package impl

import (
	"context"
	"exia/core/db/mo"
	"exia/types"
	"fmt"

	"gorm.io/gorm"
)

func (d *Store) CreatePerm(ctx context.Context, perm mo.Perm) (newPerm mo.Perm, err error) {
	if err = d.DB.WithContext(ctx).
		Create(&perm).Error; err != nil {
		return
	}
	newPerm = perm
	return
}

func (d *Store) CreatePerms(ctx context.Context, perms []mo.Perm) (err error) {
	if len(perms) == 0 {
		return fmt.Errorf("perm list is empty")
	}
	if err = d.DB.WithContext(ctx).
		CreateInBatches(perms, 50).Error; err != nil {
		return
	}
	return
}

func (d *Store) UpdatePerm(ctx context.Context, id int, permCond mo.Perm, rows []string) (err error) {
	if id <= 0 {
		err = fmt.Errorf("id is illegal: %v", id)
		return
	}
	return d.DB.WithContext(ctx).
		Model(&mo.Perm{}).
		Select(rows).Omit("id", "created_at", "deleted_at", "is_del").
		Where("id=?", id).
		Updates(permCond).Error
}

func (d *Store) SavePerm(ctx context.Context, perm mo.Perm) (err error) {
	if perm.Id <= 0 {
		err = fmt.Errorf("id is illegal: %v", perm.Id)
		return
	}
	return d.DB.WithContext(ctx).
		Model(&mo.Perm{}).
		Select("*").Omit("id", "created_at", "deleted_at", "is_del").
		Where("id=?", perm.Id).
		Updates(perm).Error
}

func (d *Store) UpdatePerms(ctx context.Context, permIds []int, permCond mo.Perm, rows []string) (err error) {
	if len(permIds) == 0 {
		return fmt.Errorf("ids must not be null")
	}
	return d.DB.WithContext(ctx).
		Model(&mo.Perm{}).
		Select(rows).
		Where("id in (?)", permIds).
		Updates(permCond).Error
}

func (d *Store) SavePerms(ctx context.Context, perms []mo.Perm) (err error) {
	if len(perms) == 0 {
		return fmt.Errorf("perm list is empty")
	}
	err = d.DB.WithContext(ctx).
		Session(&gorm.Session{PrepareStmt: true}).
		Transaction(func(tx *gorm.DB) error {
			for _, perm := range perms {
				if perm.Id <= 0 {
					return fmt.Errorf("id is illegal: %v", perm.Id)
				}
				if txErr := tx.
					Select("*").Omit("id", "created_at", "deleted_at", "is_del").
					Where("id=?", perm.Id).
					Updates(&perm).Error; txErr != nil {
					return txErr
				}
			}
			return nil
		})
	return
}

func (d *Store) DeletePerm(ctx context.Context, permId int) error {
	if permId <= 0 {
		return fmt.Errorf("id is illegal: %v", permId)
	}
	return d.DB.WithContext(ctx).Delete(&mo.Perm{}, permId).Error
}

func (d *Store) DeletePerms(ctx context.Context, permIds []int) error {
	if len(permIds) == 0 {
		return fmt.Errorf("ids must not be null")
	}
	return d.DB.WithContext(ctx).Delete(&mo.Perm{}, permIds).Error
}

func (d *Store) GetPermById(ctx context.Context, permId int) (perm mo.Perm, err error) {
	if permId <= 0 {
		err = fmt.Errorf("id is illegal: %v", permId)
		return
	}
	err = d.DB.WithContext(ctx).First(&perm, permId).Error
	return
}

func (d *Store) GetPerm(ctx context.Context,
	fns ...types.DbOpt,
) (perm mo.Perm, err error) {
	var conn *gorm.DB
	conn = d.DB.WithContext(ctx)
	for _, fn := range fns {
		conn = fn(conn)
	}
	err = conn.First(&perm).Error
	return
}

func (d *Store) GetPerms(ctx context.Context,
	fns ...types.DbOpt,
) (perms []mo.Perm, count int, err error) {
	perms = make([]mo.Perm, 0)
	var conn *gorm.DB
	conn = d.DB.WithContext(ctx)
	var num int64
	if err = conn.Model(&mo.Perm{}).Count(&num).Error; err != nil {
		return
	}
	count = int(num)

	for _, fn := range fns {
		conn = fn(conn)
	}

	err = conn.Find(&perms).Error
	return
}
