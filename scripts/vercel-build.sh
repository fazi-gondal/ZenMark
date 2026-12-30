#!/usr/bin/env sh
set -eu

GO_VERSION="1.27.3"

if ! command -v go >/dev/null 2>&1; then
  ARCH="$(uname -m)"
  case "$ARCH" in
    x86_64|amd64) GO_ARCH="amd64" ;;
    aarch64|arm64) GO_ARCH="arm64" ;;
    *)
      echo "Unsupported architecture: $ARCH" >&2
      exit 1
      ;;
  esac

  echo "Installing Go ${GO_VERSION} (${GO_ARCH})..."
  rm -rf /tmp/go
  curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-${GO_ARCH}.tar.gz" | tar -C /tmp -xz
  export PATH="/tmp/go/bin:$PATH"
fi

go version
export GOTOOLCHAIN=auto
go tool mygo build -platform web
