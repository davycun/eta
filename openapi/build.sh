#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
if command -v pyenv >/dev/null 2>&1; then
    interpreter=$(pyenv which python)
else
    interpreter=$(command -v python3)
fi
exec uv run --project openapi --python "$interpreter" --no-managed-python --no-python-downloads --locked openapi/build.py "$@"
