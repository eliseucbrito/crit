package session

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/tomasz-tomczyk/crit/internal/vcs"
)

type countingDiffVCS struct {
	vcs.VCS
	calls atomic.Int32
}

func (c *countingDiffVCS) FileDiffBetweenSHAs(path, oldPath, base, head, dir string, ws bool) ([]vcs.DiffHunk, error) {
	c.calls.Add(1)
	return c.VCS.FileDiffBetweenSHAs(path, oldPath, base, head, dir, ws)
}

// Concurrent requests for one lazy file must share a single successful load.
func TestEnsureRangeFileLoaded_ConcurrentCallersDiffOnce(t *testing.T) {
	s, lazyPath, _ := rangeLazyFixture(t)
	counter := &countingDiffVCS{VCS: s.VCS}
	s.VCS = counter

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := s.EnsureRangeFileLoaded(lazyPath); err != nil {
				t.Errorf("EnsureRangeFileLoaded: %v", err)
			}
		}()
	}
	wg.Wait()

	if got := counter.calls.Load(); got != 1 {
		t.Fatalf("FileDiffBetweenSHAs called %d times, want 1", got)
	}
}
