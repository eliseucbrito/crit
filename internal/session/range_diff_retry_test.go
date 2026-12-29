package session

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tomasz-tomczyk/crit/internal/vcs"
)

// rangeLazyFixture builds a range session over lazyFileThreshold+1 modified
// docs and returns it with the last (lazy) file's path and the real base SHA.
func rangeLazyFixture(t *testing.T) (s *Session, lazyPath, base string) {
	t.Helper()
	dir := initTestRepo(t)
	total := lazyFileThreshold + 1
	for i := 0; i < total; i++ {
		writeFile(t, filepath.Join(dir, fmt.Sprintf("doc%03d.md", i)), fmt.Sprintf("# base %d\nline two\n", i))
	}
	gitT(t, dir, "add", ".")
	gitT(t, dir, "commit", "-m", "base docs")
	base = gitT(t, dir, "rev-parse", "HEAD")
	for i := 0; i < total; i++ {
		writeFile(t, filepath.Join(dir, fmt.Sprintf("doc%03d.md", i)), fmt.Sprintf("# head %d\nline two\n", i))
	}
	gitT(t, dir, "add", ".")
	gitT(t, dir, "commit", "-m", "head docs")
	head := gitT(t, dir, "rev-parse", "HEAD")

	s = &Session{Mode: "git", RepoRoot: dir, OutputDir: dir, VCS: &vcs.GitVCS{}}
	if err := s.SetFocus(Focus{Kind: FocusRange, BaseSHA: base, HeadSHA: head, DiffScope: DiffScopeLayer}); err != nil {
		t.Fatal(err)
	}
	lazyPath = fmt.Sprintf("doc%03d.md", lazyFileThreshold)
	if fe := s.fileByPathLocked(lazyPath); fe == nil || !fe.Lazy {
		t.Fatalf("expected %s to be lazy", lazyPath)
	}
	return s, lazyPath, base
}

// A range diff that fails (e.g. the base SHA is not fetched yet) must surface
// as an error and leave the file lazy, so the next request retries instead of
// serving an empty diff for the whole daemon life.
func TestEnsureRangeFileLoaded_DiffFailureIsNotCached(t *testing.T) {
	s, lazyPath, base := rangeLazyFixture(t)
	s.Focus.BaseSHA = strings.Repeat("a", 40) // object not in the repo

	err := s.EnsureRangeFileLoaded(lazyPath)
	if err == nil {
		t.Fatal("expected an error when the range diff fails")
	}
	if snap, ok := s.GetFileDiffSnapshot(lazyPath, false); ok {
		t.Fatalf("expected no snapshot on diff failure, got %v", snap)
	}
	if !s.fileByPathLocked(lazyPath).Lazy {
		t.Fatal("failed load must leave Lazy=true")
	}

	// The object becomes available: the same file now loads.
	s.Focus.BaseSHA = base
	if err := s.EnsureRangeFileLoaded(lazyPath); err != nil {
		t.Fatalf("retry should succeed, got %v", err)
	}
	snap, ok := s.GetFileDiffSnapshot(lazyPath, false)
	if !ok {
		t.Fatal("GetFileDiffSnapshot failed after retry")
	}
	if hunks, _ := snap["hunks"].([]vcs.DiffHunk); len(hunks) == 0 {
		t.Fatal("expected hunks after retry")
	}
}
