#!/bin/bash

# 部署脚本
# 用法: ./deploy.sh [端口号]
# 默认端口: 80

HTTP_PORT=${1:-80}

set -e

# Ubuntu得先安装lsof: apt install lsof -y

# kill[SIGTERM]等待优雅退出, 切记不能kill -9[SIGKILL]
# && GOOS=darwin GOARCH=amd64 go build -o /tmp/app \
# && GOOS=linux GOARCH=amd64 go build -o /tmp/app \
cd /Users/zhangzelong/code/armylong-go \
&& GOOS=linux GOARCH=amd64 go build -o /tmp/app \
&& scp /tmp/app ubt1:/tmp/app \
&& ssh ubt1 "lsof -iTCP:80 -sTCP:LISTEN -c app -t | xargs kill 2>/dev/null; sleep 2" \
&& ssh ubt1 "mv /tmp/app ~/app && chmod +x ~/app" \
&& ssh ubt1 "nohup env HTTP_PORT=$HTTP_PORT ~/app > ~/app.log 2>&1 &" \
&& ssh ubt1 "tail -f ~/app.log"


######## 想要long-cli的脚本也从静态服务器上获取的话, 
######## 就得同步修改 armylong-go/internal/common/config/ws_long_cli.go:LongCliCDNBaseURL的host值
######## 且执行bootstrap脚本的时候, 指定--cdn参数
######## (只要改了配置, 这里一定要加cdn参数, 否则脚本还是从主服务器上下载, 但是主服务器校验md5已经从静态服务器上获取了, 很容易就会导致两边对不上)