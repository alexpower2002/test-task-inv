package channel

import "errors"

var (
	ErrTransientFailure = errors.New("transient delivery failure")
	ErrPermanentFailure = errors.New("permanent delivery failure")
)
