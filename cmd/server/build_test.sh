#!/bin/sh
# 从主入口链接完整程序，覆盖 OAuth2 和 customsql 的两种构建模式。
set -eu
cd "$(dirname "$0")/../.."
output=$(mktemp -d)
trap 'rm -rf "$output"' EXIT

for enabled in 0 1; do
    echo "CGO_ENABLED=$enabled go build ."
    CGO_ENABLED=$enabled go build -o "$output/eta" .
done
