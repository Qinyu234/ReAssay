package world

import "errors"

var (
	ErrInvalidPath        = errors.New("invalid subtree path")
	ErrEscapes            = errors.New("path escapes subtree")
	ErrNotRegular         = errors.New("target is not a subtree-regular file")
	ErrNotVisible         = errors.New("path is not visible")
	ErrCaseCollision      = errors.New("path collides with an existing name that differs only by case")
	ErrRenameTargetExists = errors.New("rename destination already present")
)
