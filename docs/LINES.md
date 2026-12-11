# Rancher lines, charts branches and bump PRs

This document explains how rancher-assets treats each Rancher minor, a **line**: which charts branches it reads, when it builds dev or prod images, and which rancher/rancher branch gets the bump PR.

The lines **2.17** (the line of `main`, not released) and **2.16** (released) are the running example. For the next bump, read 2.18 and 2.17.

See [BACKGROUND.md](BACKGROUND.md) for the architecture, [LOCK-FILE.md](LOCK-FILE.md) for `lock.yaml`, and [CONTRIBUTING.md](CONTRIBUTING.md#adding-a-rancher-minor-that-is-not-released-yet) for the steps of adding a line.

---

## The model

> Written for a git mirror that serves `staging` and `production`. Constraints lists what changes while it does not.

1. rancher/charts keeps one catalog in `staging` (everything, release candidates included) and `production` (released versions). It serves **every** Rancher version: each chart version carries `catalog.cattle.io/rancher-version`, and a server sees only the versions for it.
2. A **line** is a Rancher minor. rancher-assets builds one image of the catalog per line, tagged with the minor (`v2.17-<ts>-dev`).
3. rancher-assets does not need to know which chart came. Any new `staging` commit changes `lock.yaml` at the next bump, and new images are built.
4. push-to-rancher opens the PRs in rancher/rancher: one to `main` for the line of `main`, and one to each release branch for its own line.

Config of the example:

| Line | rancher-branch | dev     | prod                        |
| ---- | -------------- | ------- | --------------------------- |
| 2.16 | release/v2.16  | staging | production                  |
| 2.17 | main           | staging | none until 2.17 is released |

In rancher/rancher, a branch under development (`main`) bakes the dev branch of the catalog as `chartDefaultBranch`, and a release branch bakes the production one when it is released.

---

## What rancher-assets knows about a line

- **The tarball cache is not filtered.** `scripts/build-cache.sh` loops over `.entries | keys[]` and caches every version that has a `digest`.
    - Entries without a digest are skipped.
    - No filter by line or by `catalog.cattle.io/rancher-version`.
    - The image content depends only on the charts commit.
- **The minor routes 4 things, never content:**
    - the tag and labels (`v2.17-<ts>-dev`),
    - the Dockerfile that is built (`DOCKERFILE ?= Dockerfile.$(RANCHER_MINOR)` in the Makefile),
    - the target branch of the bump PR (`VERSION_BRANCH_MAP` in `.github/workflows/push-to-rancher/common.sh`),
    - the pin major in `update-pins.sh` (`95 + minor`: 111 for 2.16, 112 for 2.17). A pin whose chart has no entry of that major stays as it is.
- **The catalog of a branch has the charts of every line.** An image of one line also carries the charts staged for the next one, and a server of the older line ignores them by their `rancher-version`.
- **The Dockerfile templates seed the cache from a literal previous image** (`FROM rancher/rancher-assets:<tag> AS rancher-assets-cache`), the same for every line. The dev and prod templates seed from different images.
- **Detector** (`.github/scripts/detect-release-targets.sh`):
    - a minor is prod only when its prod charts commit moves in `lock.yaml`,
    - a new minor, or a minor without prod refs, is dev.
- **Pins** (`update-pins.sh`) apply only to a dev image (tag ending in `-dev`) of a Rancher branch whose `chartDefaultBranch` is on the new catalog. For anything else the script does nothing.

---

## Rules of a line

| | Unreleased line (the line of `main`) | Released line |
|---|---|---|
| `config.yaml` | `dev` only | `prod` and `dev` |
| Dockerfiles | `Dockerfile.<minor>-dev` | `Dockerfile.<minor>` and `Dockerfile.<minor>-dev` |
| `lock.yaml` | `dev` refs only, no `prod:` block | `prod` and `dev` refs |
| Tags | always `v<minor>-<ts>-dev` | `v<minor>-<ts>-dev`, and `v<minor>-<ts>` when the prod charts commit moves |

- **Why dev-only until released:** if an unreleased line had a prod section, each production change would move its prod commit and publish `v<minor>-<ts>` (no `-dev`) to Docker Hub and the Prime registries.
- **`prod` is optional, but complete when present.** A half defined `prod` is an error, `dev` is always required.
- **A released line cannot lose its `prod` section.** `generate` refuses a config where a line has prod refs in `lock.yaml` and no `prod` in `config.yaml`: a typo or a wrong indentation would otherwise turn a released line into a dev-only one without an error. To do it on purpose, remove its prod refs from `lock.yaml` first.
- **The generator never deletes a Dockerfile.** A line that leaves the config is archived to `dockerfiles/archived/` and its lock entry is dropped.
- **A minor that is not in `VERSION_BRANCH_MAP` fails** at the first tag, with "No branch mapping found".

---

## Lifecycle of the lines

### 1. A new minor appears, as the line of `main` (example: 2.17)

1. Add it to `config.yaml` with a `dev` section and **no** `prod` section, and `rancher-branch: main`.
2. Run `make update` (not `make generate`: the new line has no refs in `lock.yaml` yet). It creates `Dockerfile.<minor>-dev` and the `dev` entry of the lock.
3. Add the minor to `VERSION_BRANCH_MAP` in the **same PR**: the new line to `main`, and the previous one to its release branch (it was going to `main` before).
4. Merge. Then:
    - Auto Release sees a new Dockerfile of a minor with no earlier prod commit in the lock, so the target is **dev**: one tag, `v<minor>-<ts>-dev`. The previous line is not rebuilt, because its Dockerfiles and lock entry did not change.
    - `release.yml` builds the image, caches the tarballs and pushes it to Docker Hub and the Prime staging registry.
    - When the release is published, push-to-rancher opens **one PR against `main`**: the new `defaultAssetsImage` and, in a second commit, the pins of the major of the line. A chart with no entry of that major keeps its pin, and the PR body lists it.
    - From then on, an image of the previous line opens a PR against its release branch only.

### 2. Steady state (two lines)

Every bump that finds a new commit of the dev branch moves the lock of both lines and builds two dev images with the same catalog. Each opens a PR in its own branch, with the pins of its own major. A prod tag exists only for the released line, and only when its production commit moves.

### 3. The line of `main` is released (example: 2.17 GA)

1. Add the `prod` section to the line in `config.yaml`, change its `rancher-branch` to the new release branch, and run `make update`. From then on `generate` refuses to drop `prod`.
2. Cut `release/v2.17` from `main`. In the map: `["2.18"]="main"`, `["2.17"]="release/v2.17"`, and the older lines as they were.
3. Add 2.18 as a new dev-only line, as in phase 1, in the same PR as the map.
4. The release branch bakes the production branch of the catalog when it is released.

### 4. A line is no longer supported (example: 2.16 EOL)

Remove it from `config.yaml` and from the map. `generate` archives its Dockerfiles and drops its lock entry.

### 5. The mirror serves `staging` and `production`

Nothing in the flow changes shape, only names:
- the `dev` branch of each line in `config.yaml` becomes `staging`, and `main` bakes `staging` (`update-pins.sh` accepts both names);
- the copy workflows and their branches stay while any released Rancher bakes the copy, and stop when none does.

---

## Flow

The example: 2.17 unreleased (green), 2.16 released. Yellow are the mirror branches that stand in for `staging` and `production` while the mirror does not serve those.

```mermaid
flowchart LR
  subgraph CH["rancher/charts"]
    ST["staging"]
    PRD["production"]
    CD["copy-to-dev.yaml: forced move after each merge"]
    CR["copy-to-release.yaml: forced move after each push"]
    BA["bump-assets.yaml: 20 min after a pinned chart is staged"]
    ST --> CD
    PRD --> CR
    ST --> BA
  end

  subgraph MIR["git mirror git.rancher.io: the branches it serves"]
    DEV["dev-v2.16: same tree as staging"]
    REL["release-v2.16: same tree as production"]
  end
  CD --> DEV
  CR --> REL

  subgraph RA["rancher/rancher-assets"]
    CFG216["config.yaml 2.16: prod = release-v2.16, dev = dev-v2.16, rancher-branch release/v2.16"]
    CFG217["config.yaml 2.17: dev = dev-v2.16, no prod, rancher-branch main"]
    CRON["PR Builder Cron: schedule, or repository_dispatch"]
    UPD["make update: git ls-remote on the mirror, then generate"]
    LOCK["bump PR: lock.yaml and Dockerfiles, auto-merged to main"]
    AR["Auto Release: detect-release-targets, one target per changed minor"]
    T216D["tag v2.16-TS-dev"]
    T216P["tag v2.16-TS, only if the release-v2.16 commit moved"]
    T217["tag v2.17-TS-dev, always dev"]
    RELWF["release.yml: build, cache the chart tarballs, push the image"]
    P2R["push-to-rancher.yml on release published, with VERSION_BRANCH_MAP"]
    CFG216 --> UPD
    CFG217 --> UPD
    CRON --> UPD
    UPD --> LOCK --> AR
    AR --> T216D
    AR --> T216P
    AR --> T217
    T216D --> RELWF
    T216P --> RELWF
    T217 --> RELWF
    RELWF --> P2R
  end
  BA -->|"repository_dispatch charts-staged-pinned"| CRON
  DEV -.->|"refs"| UPD
  REL -.->|"refs"| UPD
  RELWF --> REG["Docker Hub and Prime staging. Prod tags also go to Prime prod"]

  subgraph RR["rancher/rancher"]
    MAIN["main, line 2.17: chartDefaultBranch dev-v2.16"]
    R216["release/v2.16, line 2.16: dev builds bake dev-v2.16, GA builds bake release-v2.16"]
    AA["auto-approve workflow: approve, auto-merge, re-run failed checks"]
    MAIN --> AA
    R216 --> AA
  end
  P2R -->|"2.17: image and pins of major 112"| MAIN
  P2R -->|"2.16: image and pins of major 111"| R216
  MAIN -.->|"ClusterRepo branch"| DEV
  R216 -.->|"dev builds"| DEV
  R216 -.->|"GA builds"| REL

  classDef mirror fill:#fff3cd,stroke:#997404,color:#000
  classDef new fill:#d1e7dd,stroke:#0f5132,color:#000
  class DEV,REL mirror
  class CFG217,T217 new
```

Reading it:
- The dev charts input of both lines is the same branch, `dev-v2.16` (partner and rke2 are their `main`). The two dev images have the same catalog and differ in the labels, the target branch and the pin major.
- The line with a prod section gets a prod tag only when its production commit moves. The unreleased line has no prod refs, so it never does.
- Nothing about a chart is known by rancher-assets: a new `staging` commit moves the dev branch, and at the next bump (the schedule, or the dispatch of a pinned chart) the lock moves and both dev images are built.

---

## Constraints

Constraint 2 holds only while the git mirror does not serve `staging` and `production`. Constraints 1, 3 and 4 hold regardless.

1. **rancher-assets resolves and fetches its charts branches through the git mirror** (`git.rancher.io`): the URL in `config.yaml` and the `git ls-remote` of the lock refresh (`internal/lockfile/upstream.go`). Every branch a line reads has to be one the mirror serves.
2. **While the mirror serves only `dev-vX.Y` and `release-vX.Y` branches**, `staging` and `production` are copied to them by rancher/charts (`copy-to-dev.yaml`, `copy-to-release.yaml`, each switched on by a repository variable), and the lines read the copies.
3. **A released Rancher server bakes the charts branch of its release** (the tag's `build.yaml`). That branch has to exist as long as the line is supported, even after the mirror serves `production`.
4. **An unreleased line must be dev-only** (see Rules of a line).

---

## Where each rule lives

| Rule | Where |
|---|---|
| `prod` optional, `dev` required, `HasProd` | `internal/config/config.go` |
| No `prod:` block, an empty prod set is not a change | `internal/lockfile/lock.go` |
| Only `Dockerfile.<minor>-dev` for a line without prod, no `[prod]` queries | `internal/generator/generator.go`, `internal/cmd/generate.go` |
| A released line cannot lose its `prod` section | `internal/cmd/generate.go` (`checkReleasedLinesKeepProd`) |
| Prod only when the prod charts commit moved | `.github/scripts/detect-release-targets.sh` |
| Branches of a tag | `.github/workflows/push-to-rancher/common.sh` (`VERSION_BRANCH_MAP`), `tests/branch_map_test.sh` |
| Pins of a dev image | `.github/workflows/push-to-rancher/update-pins.sh`, `tests/update-pins_test.sh` |
| Cache of the tarballs | `scripts/build-cache.sh` |
