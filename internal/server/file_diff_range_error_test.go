package server

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tomasz-tomczyk/crit/internal/vcs"
)

// A range diff that cannot be generated must answer 5xx so the UI shows an
// error instead of "These hunks are no longer in the diff", and a later
// request must succeed once the base object is available.
func TestHandleFileDiff_RangeDiffFailureIsErrorThenRetries(t *testing.T) {
	dir := initTestGitRepo(t)
	writeGitFile(t, filepath.Join(dir, "a.go"), "package a\n")
	gitCommit(t, dir, "add", "a.go")
	gitCommit(t, dir, "commit", "-m", "base")
	base := gitCommit(t, dir, "rev-parse", "HEAD")
	writeGitFile(t, filepath.Join(dir, "a.go"), "package a\n\nvar X = 1\n")
	gitCommit(t, dir, "commit", "-am", "head")
	head := gitCommit(t, dir, "rev-parse", "HEAD")

	session := &Session{
		Mode:     "git",
		RepoRoot: dir,
		VCS:      &vcs.GitVCS{},
		Focus: Focus{
			Kind: FocusRange, BaseSHA: strings.Repeat("a", 40), HeadSHA: head, DiffScope: DiffScopeLayer,
		},
		Files: []*FileEntry{{
			Path: "a.go", AbsPath: filepath.Join(dir, "a.go"), Status: "modified", FileType: "code", Lazy: true,
		}},
	}
	session.InitTestChannels()
	t.Cleanup(session.QuiesceForTest)
	s, err := NewServer(session, frontendFS, "", false, "", "", "test", 0, "")
	if err != nil {
		t.Fatal(err)
	}
	s.projectDir = dir
	s.homeDir = t.TempDir()

	get := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest("GET", "/api/file/diff?path=a.go", nil))
		return w
	}

	if w := get(); w.Code < 500 {
		t.Fatalf("status=%d body=%s, want 5xx", w.Code, w.Body.String())
	}

	session.Focus.BaseSHA = base
	w := get()
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "var X = 1") {
		t.Fatalf("retry: status=%d body=%s", w.Code, w.Body.String())
	}
}
