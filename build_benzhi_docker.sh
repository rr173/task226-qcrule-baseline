#!/usr/bin/env bash
# 评测构建脚本：构建 benzhi.Dockerfile 指定平台镜像。
# usage: bash build_benzhi_docker.sh <镜像名> <平台>
#   平台示例: linux/amd64  linux/arm64
set -euo pipefail

IMAGE_NAME="${1:?usage: bash build_benzhi_docker.sh <镜像名> <平台>}"
PLATFORM="${2:?usage: bash build_benzhi_docker.sh <镜像名> <平台>}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

echo "building $IMAGE_NAME for $PLATFORM"
docker buildx build --platform "$PLATFORM" --load -f benzhi.Dockerfile -t "$IMAGE_NAME" .
echo "done: $IMAGE_NAME"
