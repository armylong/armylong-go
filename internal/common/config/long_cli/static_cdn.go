package longcli

import (
	"fmt"

	"github.com/armylong/armylong-go/internal/common/config"
)

// LongCliCDNBaseURL Agent二进制CDN基础路径 (没有部署静态服务器的时候, localhost就相当于用当前服务器的静态文件目录)
var LongCliCDNBaseURL = fmt.Sprintf("http://%s/static/long-cli/_index/assets/shell", config.CdnHost)
