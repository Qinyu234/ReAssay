package kernel

import "errors"

var ErrConflict = errors.New("version conflict")

var ErrTargetExists = errors.New("target already exists")

var ErrNoParent = errors.New("target directory does not exist")

var ErrNoActor = errors.New("no actor: the write entry point does not accept anonymous changes")
