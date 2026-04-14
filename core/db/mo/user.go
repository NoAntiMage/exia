package mo

type User struct {
	BaseModel
	Username string  `json:"username"`
	Realname string  `json:"realname"`
	UserType string  `json:"user_type"`
	Password string  `json:"password" gorm:"-"`
	Passwd   string  `json:"-" gorm:"column:password"`
	Email    *string `json:"email"`
	Phone    *string `json:"phone"`
	Gender   *string `json:"gender"`

	Roles []Role `json:"user_roles,omitempty" gorm:"many2many:user__role"`
}

func (t *User) TableName() string {
	return "user"
}

type UserFilter struct {
	UserName *string
	NickName *string
}

type UserUpdate struct {
	UserType string
}
