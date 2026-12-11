# Automation

What runs on its own, in the order a change travels from a chart in `rancher/charts` to a PR in `rancher/rancher`, and what is still done by hand.

See [LINES.md](LINES.md) for the lines and the charts branches that this chain works on, [LOCK-FILE.md](LOCK-FILE.md) for `lock.yaml`, and [RELEASE-TEAM-GUIDE.md](RELEASE-TEAM-GUIDE.md) for the release procedure.

## The chain

| # | Where | Workflow | Starts when | What it does |
|---|-------|----------|-------------|--------------|
| 1 | rancher/charts | `bump-assets.yaml` | A version of a chart that Rancher pins is added to `staging` (it waits 20 minutes after the last such merge) | Sends a `repository_dispatch` of type `charts-staged-pinned` to this repository, so the new version does not wait for the schedule |
| 2 | this repo | `pr-builder-cron.yml` | Schedule (Monday and Wednesday, 11:00 UTC), the dispatch of step 1, or by hand | Runs `make update`. If the chart refs or the generated files changed, it pushes a timestamped branch and opens the PR "Bump chart references and update generated files" with the label `status/auto-created`. See [bump-pr-builder](../.github/workflows/bump-pr-builder/README.md) |
| 3 | this repo | `pr-ci.yml`, `pr-smoke-test.yml` | A PR is opened | CI runs the tests, `make generate` and `./scripts/verify`. The smoke test builds the Dockerfiles that the PR changes |
| 4 | this repo | `auto-merge-bump-pr.yml` | The label is set on the bump PR of step 2 | Waits for the checks `Lint`, `Test & Verify` and `summary`, then approves and squash-merges. It only acts on the PR of the bot, from a branch of this repository, against `main` |
| 5 | this repo | `auto-release.yml` | A push to `main` that changes `dockerfiles/**` or `lock.yaml` | `detect-release-targets.sh` gives one target per changed minor, and a CalVer tag is pushed for each: `v<minor>-<timestamp>-dev`, or `v<minor>-<timestamp>` when the prod charts commit of the minor moved |
| 6 | this repo | `release.yml` | A `v*` tag | Creates a draft release, builds the image and pushes it to Docker Hub and the Prime staging registry (a prod tag also goes to the Prime production registry), uploads the image lists to the release, and publishes it |
| 7 | this repo | `push-to-rancher.yml` | A release is published, or by hand with a git ref and a minor | For each branch of `VERSION_BRANCH_MAP`, opens a PR in rancher/rancher with the new `defaultAssetsImage`, and for a dev image the new chart pins as a second commit. If the bot already has a PR open for the branch, it updates that one. See [push-to-rancher](../.github/workflows/push-to-rancher/README.md) |
| 8 | rancher/rancher | `auto-approve-rancher-assets.yml` | A schedule | Checks that the PR changes only the files of an image bump and that `chart/values.yaml` is exactly the tag of its title, approves it, enables auto-merge, and re-runs the failed checks |

Every step that has to start another workflow does it with a GitHub App token, because the events of the default `GITHUB_TOKEN` do not start workflows: the tags of step 5 (to start step 6), and the publication of the release in step 6 (to start step 7).

## Not automated

- **The base images.** `base-image.bci-base` and `base-image.bci-micro` in `config.yaml` are pinned by digest and changed by hand. No workflow updates them. To investigate: Renovate or UpdateCLI.
- **The pins of a release.** `update-pins.sh` only handles a dev image. For a prod image the PR in rancher/rancher has the image only, and the chart pins (which are release candidates until someone sets the final versions) are changed by hand in the release PR.
- **A prod image for any other reason.** A line gets a prod tag only when its prod charts commit moves. To ship a prod image for another reason (a change in a template, a new base image), push a prod CalVer tag by hand: `release.yml` builds any `v*` tag.
- **A new Rancher line, and its release.** Adding it to `config.yaml`, to `VERSION_BRANCH_MAP`, and later adding its `prod` section are manual steps. See [LINES.md](LINES.md#lifecycle-of-the-lines).
