#!/bin/bash

# 部署脚本
# 用法: ./deploy.sh [端口号]
# 默认端口: 80

HTTP_PORT=${1:-80}

set -e

cd /Users/zhangzelong/code/armylong-go \
&& GOOS=darwin GOARCH=amd64 go build -o /tmp/app \
&& scp /tmp/app mac14:~ \
&& rm /tmp/app \
&& ssh mac14 "lsof -ti:$HTTP_PORT | xargs kill -9 2>/dev/null" \
&& ssh mac14 "nohup env HTTP_PORT=$HTTP_PORT ~/app > ~/app.log 2>&1 &" \
&& ssh mac14 "tail -f ~/app.log"