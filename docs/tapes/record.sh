#!/usr/bin/env bash
# Record the docs' GIF with VHS in Docker, from the program built from this tree.
set -euo pipefail
cd "$(dirname "$0")/../.."

make build
docker run --rm --user "$(id -u):$(id -g)" --env HOME=/tmp -v "$PWD":/vhs \
    ghcr.io/charmbracelet/vhs:latest docs/tapes/demo.tape
