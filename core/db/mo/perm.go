package mo

// perm, short for permission

type Perm struct {
	BaseModel

	PermName     string
	PermId       int
	ParentPermId int
	PermKey      string

	Roles []Role `gorm:"many2many:role__perm"`
}

func (t *Perm) TableName() string {
	return "perm"
}
