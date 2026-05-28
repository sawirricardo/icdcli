#!/bin/sh
set -eu

repo="${ICDCLI_REPO:-sawirricardo/icdcli}"
version="${ICDCLI_VERSION:-latest}"
install_dir="${ICDCLI_INSTALL_DIR:-${HOME:-}/.local/bin}"
binary_name="${ICDCLI_BIN:-icd}"
dry_run=0

usage() {
  cat <<EOF
Install icdcli.

Usage:
  curl -fsSL https://raw.githubusercontent.com/${repo}/main/install.sh | sh

Environment:
  ICDCLI_REPO         GitHub repository, default: ${repo}
  ICDCLI_VERSION      Release tag or latest, default: ${version}
  ICDCLI_INSTALL_DIR  Install directory, default: ${install_dir}
  ICDCLI_BIN          Installed command name, default: ${binary_name}

Options:
  --repo OWNER/REPO
  --version TAG
  --install-dir DIR
  --bin NAME
  --dry-run
  -h, --help
EOF
}

require_value() {
  option="$1"
  value="${2:-}"
  if [ -z "$value" ]; then
    echo "install.sh: ${option} requires a value" >&2
    exit 1
  fi
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --repo)
      require_value "$1" "${2:-}"
      repo="$2"
      shift 2
      ;;
    --version)
      require_value "$1" "${2:-}"
      version="$2"
      shift 2
      ;;
    --install-dir)
      require_value "$1" "${2:-}"
      install_dir="$2"
      shift 2
      ;;
    --bin)
      require_value "$1" "${2:-}"
      binary_name="$2"
      shift 2
      ;;
    --dry-run)
      dry_run=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "install.sh: unknown argument: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

if [ "$install_dir" = "/.local/bin" ]; then
  echo "install.sh: HOME is not set; use --install-dir or ICDCLI_INSTALL_DIR" >&2
  exit 1
fi

detect_os() {
  os="$(uname -s | tr '[:upper:]' '[:lower:]')"
  case "$os" in
    linux) echo "linux" ;;
    darwin) echo "darwin" ;;
    mingw*|msys*|cygwin*) echo "windows" ;;
    *)
      echo "install.sh: unsupported OS: $os" >&2
      exit 1
      ;;
  esac
}

detect_arch() {
  arch="$(uname -m)"
  case "$arch" in
    x86_64|amd64) echo "amd64" ;;
    arm64|aarch64) echo "arm64" ;;
    *)
      echo "install.sh: unsupported architecture: $arch" >&2
      exit 1
      ;;
  esac
}

download() {
  url="$1"
  output="$2"
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$url" -o "$output"
  elif command -v wget >/dev/null 2>&1; then
    wget -qO "$output" "$url"
  else
    echo "install.sh: curl or wget is required" >&2
    exit 1
  fi
}

verify_checksum() {
  checksums="$1"
  artifact="$2"
  artifact_name="$3"

  if [ ! -s "$checksums" ]; then
    return 0
  fi

  expected="$(grep "  ${artifact_name}\$" "$checksums" | awk '{print $1}')"
  if [ -z "$expected" ]; then
    echo "install.sh: checksum for ${artifact_name} not found; skipping verification" >&2
    return 0
  fi

  if command -v sha256sum >/dev/null 2>&1; then
    actual="$(sha256sum "$artifact" | awk '{print $1}')"
  elif command -v shasum >/dev/null 2>&1; then
    actual="$(shasum -a 256 "$artifact" | awk '{print $1}')"
  else
    echo "install.sh: sha256sum or shasum not found; skipping verification" >&2
    return 0
  fi

  if [ "$expected" != "$actual" ]; then
    echo "install.sh: checksum verification failed for ${artifact_name}" >&2
    exit 1
  fi
}

os="$(detect_os)"
arch="$(detect_arch)"
ext=""
if [ "$os" = "windows" ]; then
  ext=".exe"
fi

artifact_name="icd-${os}-${arch}${ext}"
if [ "$version" = "latest" ]; then
  release_base="https://github.com/${repo}/releases/latest/download"
else
  release_base="https://github.com/${repo}/releases/download/${version}"
fi
artifact_url="${release_base}/${artifact_name}"
checksums_url="${release_base}/checksums.txt"

if [ "$dry_run" -eq 1 ]; then
  cat <<EOF
repo=${repo}
version=${version}
os=${os}
arch=${arch}
artifact=${artifact_name}
url=${artifact_url}
install_dir=${install_dir}
binary=${binary_name}${ext}
EOF
  exit 0
fi

tmp_dir="$(mktemp -d)"
trap 'rm -rf "$tmp_dir"' EXIT INT TERM

artifact_path="${tmp_dir}/${artifact_name}"
checksums_path="${tmp_dir}/checksums.txt"

echo "Downloading ${artifact_url}" >&2
download "$artifact_url" "$artifact_path"

if download "$checksums_url" "$checksums_path" 2>/dev/null; then
  verify_checksum "$checksums_path" "$artifact_path" "$artifact_name"
fi

mkdir -p "$install_dir"
chmod +x "$artifact_path"
mv "$artifact_path" "${install_dir}/${binary_name}${ext}"

echo "Installed ${binary_name}${ext} to ${install_dir}" >&2

case ":$PATH:" in
  *":$install_dir:"*) ;;
  *)
    echo "Warning: ${install_dir} is not in PATH" >&2
    ;;
esac
