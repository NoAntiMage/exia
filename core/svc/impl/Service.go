package impl

import (
	"exia/core/db/repo"
	"exia/core/svc"
)

type Service struct {
	Store repo.Storer
}

func NewService(store repo.Storer) svc.Servicer {
	return &Service{
		Store: store,
	}
}
