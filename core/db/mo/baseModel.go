package mo

import (
	"time"

	"gorm.io/plugin/soft_delete"
)

type softDelete = soft_delete.DeletedAt

type BaseModel struct {
	Id        int        `json:"id" gorm:"primarykey"`
	CreatedAt time.Time  `json:"-" swaggerignore:"true"`
	UpdatedAt time.Time  `json:"-" swaggerignore:"true"`
	DeletedAt time.Time  `json:"-" swaggerignore:"true"`
	IsDel     softDelete `json:"-" swaggerignore:"true" gorm:"softDelete:flag,DeletedAtField:DeletedAt"`
}
