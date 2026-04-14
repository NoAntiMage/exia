package mo

type UserToRole struct {
	UserId    int  `gorm:"primaryKey"`
	RoleId    int  `gorm:"primaryKey"`
	IsBlocked bool `gorm:"default:0"`
}

func (t *UserToRole) TableName() string {
	return "user__role"
}
