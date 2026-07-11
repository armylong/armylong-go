#!/bin/bash

# 部署脚本
# 用法: ./deploy.sh [端口号]
# 默认端口: 80

HTTP_PORT=${1:-80}

set -e

# Ubuntu得先安装lsof: apt install lsof -y

# kill[SIGTERM]等待优雅退出, 切记不能kill -9[SIGKILL]
# cd /Users/zhangzelong/code/armylong-go \
# && GOOS=darwin GOARCH=amd64 go build -o /tmp/app \
# && scp /tmp/app mac14:~ \
# && rm /tmp/app \
# && ssh mac14 "lsof -ti:$HTTP_PORT | xargs kill 2>/dev/null; sleep 2" \
# && ssh mac14 "nohup env HTTP_PORT=$HTTP_PORT ~/app > ~/app.log 2>&1 &" \
# && ssh mac14 "tail -f ~/app.log"

# && ssh ubt1 "pkill -f 'app' | xargs kill 2>/dev/null; sleep 2" \

# kill[SIGTERM]等待优雅退出, 切记不能kill -9[SIGKILL]
cd /Users/zhangzelong/code/armylong-go \
&& GOOS=linux GOARCH=amd64 go build -o /tmp/app \
&& scp /tmp/app ubt1:/tmp/app \
&& ssh ubt1 "lsof -iTCP:80 -sTCP:LISTEN -c app -t | xargs kill 2>/dev/null; sleep 2" \
&& ssh ubt1 "mv /tmp/app ~/app && chmod +x ~/app" \
&& ssh ubt1 "nohup env HTTP_PORT=$HTTP_PORT ~/app > ~/app.log 2>&1 &" \
&& ssh ubt1 "tail -f ~/app.log"
