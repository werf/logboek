package stream

import (
	"io"
	"sync"
	"testing"
)

func TestStateAndModesConcurrentIndent(t *testing.T) {
	stream := NewStream(io.Discard, NewStreamState())

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			_ = stream.DoErrorWithoutIndent(func() error {
				stream.FormatAndLogF(nil, false, "message")
				return nil
			})
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			stream.FormatAndLogF(nil, false, "message")
		}
	}()

	wg.Wait()
}
