package store

import "errors"

var ErrSchemaTooNew = errors.New("database schema is newer than this application supports")
