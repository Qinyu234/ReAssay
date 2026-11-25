package world

import (
	"os"
	"path/filepath"
	"sync"
)

func removeParallel(root string) error {
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	errs := make(chan error, len(entries))
	var group sync.WaitGroup
	for _, entry := range entries {
		path := filepath.Join(root, entry.Name())
		if entry.IsDir() {
			group.Add(1)
			go func() {
				defer group.Done()
				errs <- removeParallel(path)
			}()
			continue
		}
		errs <- os.Remove(path)
	}
	group.Wait()
	close(errs)
	for removalErr := range errs {
		if removalErr != nil {
			return removalErr
		}
	}
	return os.Remove(root)
}
