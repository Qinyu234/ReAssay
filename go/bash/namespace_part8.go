package bash

func (e missingDirError) Unwrap() error {
	return ErrNotExist
}
func cdNoSuch(path string) error {
	return missingDirError{path: path}
}
