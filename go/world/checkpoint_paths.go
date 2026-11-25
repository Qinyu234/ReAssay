package world

import "fmt"

func checkpointRestore(path string, pair Pair) error {
	if pair.Inverse.Kind != KindRedirect && pair.Inverse.Kind != KindUnlink {
		return unrecoverablePair(pair, path)
	}
	return checkpointSamePath(path, pair)
}

func checkpointSamePath(path string, pair Pair) error {
	if pair.Inverse.Path != path {
		return unrecoverablePair(pair, path)
	}
	return nil
}

func unrecoverablePair(pair Pair, path string) error {
	return fmt.Errorf("forward=%s inverse=%s path=%s", pair.Forward.Kind, pair.Inverse.Kind, path)
}
