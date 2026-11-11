package keystone

import "errors"

// errNotImplemented is returned by commands whose behavior has not been written yet.
var errNotImplemented = errors.New("command not implemented")
var ErrSchemaTooNew = errors.New("schema version not supported")
