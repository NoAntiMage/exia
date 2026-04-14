package mo

type RoleToPerm struct {
	RoleId    int  `gorm:"primaryKey"`
	PermId    int  `gorm:"primaryKey"`
	IsBlocked bool `gorm:"default:0"`
}

func (t *RoleToPerm) TableName() string {
	return "role__perm"
}
