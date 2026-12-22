#!/usr/bin/env bash

set -euo pipefail

TAILWIND_VERSION="v3.4.17"

cleanup() {
    echo "Cleaning up..."
    rm -f tailwindcss tailwindcss.exe
    echo "Cleanup complete."
}

trap cleanup EXIT

if [ $# -ne 1 ]; then
    echo "Usage: $0 [windows|linux|mac]" >&2
    exit 1
fi

detect_arch() {
    local machine
    machine="$(uname -m)"
    case "${machine}" in
        x86_64|amd64)
            echo "x64"
            ;;
        aarch64|arm64)
            echo "arm64"
            ;;
        *)
            echo "Unsupported architecture: ${machine}" >&2
            exit 1
            ;;
    esac
}

detect_goarch() {
    local machine
    machine="$(uname -m)"
    case "${machine}" in
        x86_64|amd64)
            echo "amd64"
            ;;
        aarch64|arm64)
            echo "arm64"
            ;;
        *)
            echo "Unsupported architecture: ${machine}" >&2
            exit 1
            ;;
    esac
}

if [ -f .env ]; then
    set -a
    # shellcheck disable=SC1091
    source .env
    set +a
else
    echo "Warning: .env file not found; continuing with current environment." >&2
fi

run_air() {
    local config="$1"
    if command -v air >/dev/null 2>&1; then
        air -c "${config}"
    elif [ -x "${HOME}/go/bin/air" ]; then
        "${HOME}/go/bin/air" -c "${config}"
    else
        echo "Error: 'air' binary not found in PATH or ~/go/bin/air" >&2
        exit 1
    fi
}

case "$1" in
    "windows")
        curl -fsSL -o tailwindcss.exe \
            "https://github.com/tailwindlabs/tailwindcss/releases/download/${TAILWIND_VERSION}/tailwindcss-windows-x64.exe"
        chmod +x tailwindcss.exe
        docker compose up --build
        ;;
    "linux")
        tw_arch="$(detect_arch)"
        go_arch="$(detect_goarch)"
        curl -fsSL -o tailwindcss \
            "https://github.com/tailwindlabs/tailwindcss/releases/download/${TAILWIND_VERSION}/tailwindcss-linux-${tw_arch}"
        chmod +x tailwindcss
        export GOOS=linux
        export GOARCH="${go_arch}"
        run_air .air.linux.conf
        ;;
    "mac")
        tw_arch="$(detect_arch)"
        go_arch="$(detect_goarch)"
        curl -fsSL -o tailwindcss \
            "https://github.com/tailwindlabs/tailwindcss/releases/download/${TAILWIND_VERSION}/tailwindcss-macos-${tw_arch}"
        chmod +x tailwindcss
        export GOOS=darwin
        export GOARCH="${go_arch}"
        run_air .air.mac.conf
        ;;
    *)
        echo "Invalid argument. Usage: $0 [windows|linux|mac]" >&2
        exit 1
        ;;
esac
