package auth

import (
	"os"
	"path/filepath"
	"strings"
)

type reassayLitf707ee51Capture struct {
	v0 *_rac8e6f9daCtx
}

func (__liftctx *reassayLitf707ee51Capture) reassayLitf707ee51(path string, entry os.FileInfo, walkErr error) error {
	if walkErr != nil {
		return walkErr
	}
	if path != __liftctx.v0.v2 && entry.IsDir() && tripwireExcludedDirs[entry.Name()] {
		return filepath.SkipDir
	}
	relative := strings.TrimPrefix(filepath.ToSlash(path), filepath.ToSlash(__liftctx.v0.v2)+"/")
	if tripwireAllowed(relative) || !strings.HasSuffix(path, ".go") {
		return nil
	}
	source, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	for _, hit := range tripwireFind(string(source)) {
		__liftctx.v0.
			v0.Errorf("Grant outside the whitelist: %s:%s\nnew call sites must justi"+
			"fy themselves in the whitelist.", relative, hit)
	}
	return nil
}
