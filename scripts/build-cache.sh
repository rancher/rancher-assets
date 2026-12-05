#!/bin/sh

set -euo pipefail

REPO_DIR=${1?A git repository must be provided}
DEST_CACHE=${2?The destination cache directory must be provided}
CACHE_FROM=${3?A cache repository must be provided}

tmpdir=$(mktemp -d)
index="${tmpdir}/index.yaml"
git -C "${REPO_DIR}" show HEAD:index.yaml > "${index}"

for name in $(yq -re '.entries | keys[]' "${index}"); do
  present=0; cached=0; downloaded=0; skipped=0

  dest_dir="${REPO_DIR}/assets/${name}"
  for entry in $(yq -re ".entries[\"${name}\"]" "${index}" | yq -re '.[] | "\(.version)#\(.digest)#\(.urls[0])"'); do
    version=$(echo "${entry}" | cut -d'#' -f1)
    digest=$(echo "${entry}" | cut -d'#' -f2)
    url=$(echo "${entry}" | cut -d'#' -f3-)

    if [ -z "${digest}" ]; then
      skipped=$((skipped+1))
      continue
    fi

    # CAS implementation uses a 2-digit subdirectory structure to avoid too many files in a single directory
    # see https://github.com/rancher/rancher/pull/58775
    dest_path="${digest:0:2}/${digest}.tgz"
    dest="${DEST_CACHE}/${dest_path}"
    mkdir -p "$(dirname "${dest}")"

    # Original chart filename under `assets/` structure
    chart_filename="${name}-${version}.tgz"
    if [ -f "${dest}" ] ; then
      # File already present in destination (duplicated entries or re-running)
      present=$((present+1))
    elif [ -f "${CACHE_FROM}/${dest_path}" ]; then
      # CACHE_FROM provided already follows new caching implementation (resulting from running this script)
      cached=$((cached+1))
      cp "${CACHE_FROM}/${dest_path}" "${dest}"
    elif [ -f "${CACHE_FROM}/assets/${name}/${chart_filename}" ]; then
      # CACHE_FROM is an old 'assets/' based structured
      # TODO: remove this case once the cache image referenced uses the new directory structure (covered by previous case)
      cached=$((cached+1))
      cp "${CACHE_FROM}/assets/${name}/${chart_filename}" "${dest}"
    elif git -C "${REPO_DIR}" cat-file -e "HEAD:assets/${name}/${chart_filename}" 2>/dev/null ; then
      # Repository contains checked-out charts under `assets/`
      cached=$((cached+1))
      git -C "${REPO_DIR}" show "HEAD:assets/${name}/${chart_filename}" > "${dest}"
    else
      downloaded=$((downloaded+1))
      # helm does not allow downloading with a custom filename
      # also, OCI URLs with a digest ignore the version tag and produce an incorrect filename
      helm fetch "${url}" -d "${tmpdir}" >/dev/null
      mv "${tmpdir}"/*.tgz "${dest}"
    fi
  done
  echo "Processed ${name}: skipped=${skipped},present=${present},cached=${cached},downloaded=${downloaded}"
done
