#!/bin/bash

# 编译龙CLI四个平台的二进制到静态资源目录
# 用法: ./build-cli.sh

set -e

OUTPUT_DIR="assets/static/long-cli/_index/assets/shell"
SRC="./cmd/long_cli_agent/"

echo "编译 long-cli..."
GOOS=darwin GOARCH=arm64 go build -o "${OUTPUT_DIR}/long-cli-darwin-arm64" ${SRC}
GOOS=darwin GOARCH=amd64 go build -o "${OUTPUT_DIR}/long-cli-darwin-amd64" ${SRC}
GOOS=linux  GOARCH=arm64 go build -o "${OUTPUT_DIR}/long-cli-linux-arm64"  ${SRC}
GOOS=linux  GOARCH=amd64 go build -o "${OUTPUT_DIR}/long-cli-linux-amd64"  ${SRC}
echo "完成 ✓"
ls -lh "${OUTPUT_DIR}"/long-cli-*
