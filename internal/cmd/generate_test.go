//nolint:cyclop // Package average affected by Generate function's linear workflow
package cmd

import (
	"strings"
	"testing"
	"time"

	"github.com/rancher/rancher-assets/internal/config"
	"github.com/rancher/rancher-assets/internal/lockfile"
)

func build(branch string) config.BuildConfig {
	return config.BuildConfig{ChartsBranch: branch, PartnerBranch: "main", RKE2Branch: "main"}
}

func refs(branch, commit string) lockfile.UpstreamRefsSet {
	at := time.Date(2026, 12, 10, 14, 48, 44, 0, time.UTC)
	ref := func(b, c string) lockfile.UpstreamRef {
		return lockfile.UpstreamRef{FetchedAt: &at, Branch: b, Commit: c}
	}
	return lockfile.UpstreamRefsSet{
		Charts:  ref(branch, commit),
		Partner: ref("main", "partner-"+commit),
		RKE2:    ref("main", "rke2-"+commit),
	}
}

func TestCheckReleasedLinesKeepProd(t *testing.T) {
	cases := []struct {
		name    string
		cfg     config.ChartVersionConfig
		lock    lockfile.ChartVersionLock
		hasLock bool
		wantErr bool
	}{
		{
			name: "released line keeps its prod section",
			cfg:  config.ChartVersionConfig{RancherBranch: "release/v2.16", Prod: build("release-v2.16"), Dev: build("dev-v2.16")},
			lock: lockfile.ChartVersionLock{UpstreamRefs: lockfile.UpstreamRefsByBuild{
				Prod: refs("release-v2.16", "prod"), Dev: refs("dev-v2.16", "dev"),
			}},
			hasLock: true,
		},
		{
			name: "new line without prod and not in the lock yet",
			cfg:  config.ChartVersionConfig{RancherBranch: "main", Dev: build("dev-v2.16")},
		},
		{
			name: "line without prod that has dev refs only in the lock",
			cfg:  config.ChartVersionConfig{RancherBranch: "main", Dev: build("dev-v2.16")},
			lock: lockfile.ChartVersionLock{UpstreamRefs: lockfile.UpstreamRefsByBuild{
				Dev: refs("dev-v2.16", "dev"),
			}},
			hasLock: true,
		},
		{
			name: "released line that lost its prod section",
			cfg:  config.ChartVersionConfig{RancherBranch: "release/v2.16", Dev: build("dev-v2.16")},
			lock: lockfile.ChartVersionLock{UpstreamRefs: lockfile.UpstreamRefsByBuild{
				Prod: refs("release-v2.16", "prod"), Dev: refs("dev-v2.16", "dev"),
			}},
			hasLock: true,
			wantErr: true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cfg := &config.Config{ChartVersions: map[string]config.ChartVersionConfig{"2.16": c.cfg}}
			lock := &lockfile.Lock{ChartVersions: map[string]lockfile.ChartVersionLock{}}
			if c.hasLock {
				lock.ChartVersions["2.16"] = c.lock
			}

			err := checkReleasedLinesKeepProd(cfg, lock)

			if c.wantErr {
				if err == nil {
					t.Fatal("a released line that lost its prod section must be refused")
				}
				for _, want := range []string{"2.16", "prod"} {
					if !strings.Contains(err.Error(), want) {
						t.Fatalf("the error must mention %q, got: %v", want, err)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
