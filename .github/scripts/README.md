# GitHub Actions Workflow Scripts

**Primary location for all CI/CD automation scripts.**

Scripts in this directory are the canonical implementations used by GitHub Actions workflows. If local development or Makefile needs the same functionality, they should call these scripts directly rather than duplicating logic.

## Core Workflow Scripts

### Change Detection

**`detect-changed-dockerfiles.sh`** - Detects which Dockerfiles (or their inputs) changed between git refs, one path per line. A `copy-script-hash` change in `lock.yaml` reports every Dockerfile, since the copy script is not rendered into the Dockerfile text.
- Used by: `pr-smoke-test.yml`, `detect-release-targets.sh`

**`detect-release-targets.sh`** - Reduces the changed Dockerfiles to one `<minor> <build_type>` pair per minor. `prod` only when the rancher-charts prod commit moved in `lock.yaml`; otherwise `dev`. A line that is not released yet has no prod refs in `lock.yaml`, so it is always `dev`. A prod release for any other reason is a manually pushed prod tag.
- Used by: `auto-release.yml`

**`parse-dockerfile-name.sh`** - Extracts Rancher minor and build type from Dockerfile paths
- Used by: `pr-smoke-test.yml`, `auto-release.yml`

### Versioning

**`generate-calver-tag.sh`** - Generates CalVer tags with format `v{MINOR}-{YYYYMMDD}T{HHMM}Z[-dev]`
- Used by: `pr-smoke-test.yml`, `auto-release.yml`

**`create-tag.sh`** - Creates annotated git tags with metadata
- Used by: `auto-release.yml`

### Build & Release

**`generate-release-notes.sh`** - Generates release notes from metadata
- Used by: `release.yml`

**`generate-rancher-pr-body.sh`** - Generates PR body for rancher/rancher updates
- Used by: `release.yml`

## Usage from Makefile

If Makefile needs workflow functionality, call these scripts directly:

```makefile
build:
	@./.github/scripts/create-tag.sh $(DOCKERFILE) $(VERSION)
```

## Usage from Local Development

Developers can call these scripts directly for testing:

```bash
# Detect changes
./.github/scripts/detect-changed-dockerfiles.sh origin/main HEAD

# Generate a tag
./.github/scripts/generate-calver-tag.sh 2.14 prod $(git rev-parse HEAD)
```

## Design Principle

**`.github/scripts/` = Source of Truth**

- Primary implementations live here
- Workflows call these directly
- Makefile can call these directly
- `scripts/` directory is for local dev one-offs only
- No duplication between directories
