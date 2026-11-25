package world

import "fmt"

func spliceBytes(prior []byte, off, drop uint64, content []byte) ([]byte, error) {
	size := uint64(len(prior))
	if off > size || drop > size-off {
		return nil, fmt.Errorf("slice [%d,%d) out of bounds: the pre-image is only %d bytes", off, off+drop, size)
	}
	next := make([]byte, 0, len(prior)-int(drop)+len(content))
	next = append(next, prior[:off]...)
	next = append(next, content...)
	next = append(next, prior[off+drop:]...)
	return next, nil
}

func restoreSplice(prior, pre, post []byte, off, hint uint64) ([]byte, error) {
	at, err := locateSplice(prior, post, off, hint)
	if err != nil {
		return nil, err
	}
	next := make([]byte, 0, len(prior)-len(post)+len(pre))
	next = append(next, prior[:at]...)
	next = append(next, pre...)
	next = append(next, prior[at+len(post):]...)
	return next, nil
}
