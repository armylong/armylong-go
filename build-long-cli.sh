#!/bin/bash

# 编译龙CLI四个平台的二进制到静态资源目录
# 用法: ./build-cli.sh

set -e

OUTPUT_DIR="assets/static/long-cli/_index/assets/shell"
SRC="./long-cli/"

echo "编译 long-cli..."
GOOS=darwin GOARCH=arm64 go build -o "${OUTPUT_DIR}/long-cli-darwin-arm64" ${SRC}
GOOS=darwin GOARCH=amd64 go build -o "${OUTPUT_DIR}/long-cli-darwin-amd64" ${SRC}
GOOS=linux  GOARCH=arm64 go build -o "${OUTPUT_DIR}/long-cli-linux-arm64"  ${SRC}
GOOS=linux  GOARCH=amd64 go build -o "${OUTPUT_DIR}/long-cli-linux-amd64"  ${SRC}
ls -lh "${OUTPUT_DIR}"/long-cli-*

# 生成各平台二进制的MD5文件（排除已有的.md5文件）
echo "生成MD5..."
for f in "${OUTPUT_DIR}"/long-cli-darwin-* "${OUTPUT_DIR}"/long-cli-linux-*; do
    [[ "$f" == *.md5 ]] && continue
    md5 -q "$f" > "$f.md5"
    echo "  $(basename $f) -> $(cat $f.md5)"
done

echo "cli二进制编译完成 ✓"

./deploy-static.sh