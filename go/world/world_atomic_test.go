package world

import (
	"strings"
	"testing"
	"time"
)

func TestWriteBytesAtomicallyReplaces(t *testing.T) {
	w := tempWorld(t)
	first := strings.Repeat("A", 128*1024)
	second := strings.Repeat("B", 128*1024)
	if err := w.WriteBytes("big.txt", []byte(first)); err != nil {
		t.Fatal(err)
	}

	errs := make(chan error, 1)
	go func() {
		for round := 0; round < 60; round++ {
			content := first
			if round%2 == 1 {
				content = second
			}
			if err := w.WriteBytes("big.txt", []byte(content)); err != nil {
				errs <- err
				return
			}
		}
		errs <- nil
	}()

	for {
		select {
		case err := <-errs:
			if err != nil {
				t.Fatal(err)
			}
			assertFinalAtomicWrite(t, w, second)
			return
		default:
		}
		content, err := w.ReadBytes("big.txt")
		if err != nil {
			time.Sleep(time.Millisecond)
			continue
		}
		if string(content) != first && string(content) != second {
			t.Fatalf("read torn content: length %d", len(content))
		}
		time.Sleep(200 * time.Microsecond)
	}
}
