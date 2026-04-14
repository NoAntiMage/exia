package mo

type Role struct {
	BaseModel
	RoleName string
	RoleKey  string
	IsActive int

	Users []User `gorm:"many2many:user__role"`
	Perms []Perm `gorm:"many2many:role__perm"`
}

func (t *Role) TableName() string {
	return "role"
}

type RoleFilter struct {
	RoleName *string
}
