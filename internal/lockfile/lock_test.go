package lockfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var fetchedAt = time.Date(2026, 12, 10, 14, 48, 44, 0, time.UTC)

func ref(branch, commit string) UpstreamRef {
	at := fetchedAt
	return UpstreamRef{FetchedAt: &at, Branch: branch, Commit: commit}
}

func refsSet(branch, commit string) UpstreamRefsSet {
	return UpstreamRefsSet{
		Charts:  ref(branch, commit),
		Partner: ref("main", "partner-commit"),
		RKE2:    ref("main", "rke2-commit"),
	}
}

func saveAndRead(t *testing.T, lock *Lock) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "lock.yaml")
	if err := lock.Save(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// A line that is not released yet has no prod refs, and its entry must not
// carry an empty prod block.
func TestSave_DevOnlyLineHasNoProdBlock(t *testing.T) {
	lock := &Lock{ChartVersions: map[string]ChartVersionLock{
		"2.17": {UpstreamRefs: UpstreamRefsByBuild{Dev: refsSet("dev-v2.16", "dev-commit")}},
	}}

	got := saveAndRead(t, lock)

	if strings.Contains(got, "prod:") {
		t.Fatalf("the lock of a dev-only line must not have a prod block:\n%s", got)
	}
	if !strings.Contains(got, "dev:") {
		t.Fatalf("the lock must have the dev refs:\n%s", got)
	}
}

func TestSave_ReleasedLineKeepsProdBlock(t *testing.T) {
	lock := &Lock{ChartVersions: map[string]ChartVersionLock{
		"2.16": {UpstreamRefs: UpstreamRefsByBuild{
			Prod: refsSet("release-v2.16", "prod-commit"),
			Dev:  refsSet("dev-v2.16", "dev-commit"),
		}},
	}}

	got := saveAndRead(t, lock)

	for _, want := range []string{"prod:", "dev:", "prod-commit", "dev-commit"} {
		if !strings.Contains(got, want) {
			t.Fatalf("the lock must contain %q:\n%s", want, got)
		}
	}
}

// make generate runs on every pull request and the lock is checked to be
// committed, so a second run that finds the same refs must report no change.
// An empty prod set must not count as a change.
func TestUpdateUpstreamRefs_DevOnlyLine(t *testing.T) {
	lock := &Lock{ChartVersions: map[string]ChartVersionLock{}}
	dev := refsSet("dev-v2.16", "dev-commit")

	changed, err := lock.UpdateUpstreamRefs("2.17", UpstreamRefsSet{}, dev)
	if err != nil || !changed {
		t.Fatalf("a new line must be a change, got changed=%v err=%v", changed, err)
	}

	changed, err = lock.UpdateUpstreamRefs("2.17", UpstreamRefsSet{}, dev)
	if err != nil {
		t.Fatal(err)
	}
	if changed {
		t.Fatal("the same refs of a dev-only line must not be a change")
	}
}

func TestUpdateUpstreamRefs_NewDevCommitOfDevOnlyLine(t *testing.T) {
	lock := &Lock{ChartVersions: map[string]ChartVersionLock{}}
	if _, err := lock.UpdateUpstreamRefs("2.17", UpstreamRefsSet{}, refsSet("dev-v2.16", "dev-commit")); err != nil {
		t.Fatal(err)
	}

	changed, err := lock.UpdateUpstreamRefs("2.17", UpstreamRefsSet{}, refsSet("dev-v2.16", "newer-commit"))
	if err != nil || !changed {
		t.Fatalf("a new dev commit must be a change, got changed=%v err=%v", changed, err)
	}
}

// When prod is taken out of the config of a line, its refs leave the lock.
func TestUpdateUpstreamRefs_ProdRemoved(t *testing.T) {
	lock := &Lock{ChartVersions: map[string]ChartVersionLock{
		"2.17": {UpstreamRefs: UpstreamRefsByBuild{
			Prod: refsSet("release-v2.16", "prod-commit"),
			Dev:  refsSet("dev-v2.16", "dev-commit"),
		}},
	}}

	changed, err := lock.UpdateUpstreamRefs("2.17", UpstreamRefsSet{}, refsSet("dev-v2.16", "dev-commit"))
	if err != nil || !changed {
		t.Fatalf("removing prod must be a change, got changed=%v err=%v", changed, err)
	}
	if lock.ChartVersions["2.17"].UpstreamRefs.Prod != (UpstreamRefsSet{}) {
		t.Fatal("the prod refs must be cleared")
	}
}
