package secret

func loadKeyWindows(path string) ([]byte, error) {
	return loadKeyOther(path)
}
