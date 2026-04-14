package errs

import (
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// for response
var ErrBadRequest = errors.New("bad request")

var ErrNotFound = gorm.ErrRecordNotFound
var ErrBadGateway = errors.New("bad gateway")

// for logging
var ErrStoreNotFound = errors.New("store is not found")
var ErrServiceNotFound = errors.New("service is not found")
